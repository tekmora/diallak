"""List every README that does not link the hub invite.

Targets come from server/definition.json: the README of each news repository,
and the profile README of each distinct owner of those repositories. The
self-test replays planted cases against a stub forge before CI trusts the check.
"""

import argparse
import contextlib
import datetime
import html.parser
import http.client
import io
import json
import os
import re
import sys
import urllib.error
import urllib.request
from pathlib import Path

DEFAULT_DEFINITION = Path('server/definition.json')
DEFAULT_EXCEPTIONS = Path('tools/ci/readme_invite_exceptions.json')
API = 'https://api.github.com'
HTML = 'application/vnd.github.html+json'
JSON_TYPE = 'application/vnd.github+json'
TIMEOUT_SECONDS = 20
MAX_RESPONSE_BYTES = 4 * 1024 * 1024
MAX_INPUT_BYTES = 262144
MAX_REPOSITORIES = 100
MAX_EXCEPTIONS = 16
INTERVAL_DAYS = {'C': 10, 'D': 120}
EXCEPTION_KEYS = {'repository', 'path', 'reason', 'category', 'added', 'expires'}
CODE = re.compile(r'[A-Za-z0-9-]+')
REPOSITORY = re.compile(r'[A-Za-z0-9-]+/(?!\.{1,2}$)[A-Za-z0-9._-]+')


class Unreadable(Exception):
    """An input or a forge answer could not be read, so there is no verdict."""


class BadException(ValueError):
    """The exception list is not in the required shape."""


class NoRedirect(urllib.request.HTTPRedirectHandler):
    """Refuse redirects: the token stays on the API host, a moved target is reported."""

    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None


class Links(html.parser.HTMLParser):
    """Collect the target of every link in the HTML the forge renders from a README."""

    def __init__(self):
        super().__init__()
        self.targets = set()

    def handle_starttag(self, tag, attrs):
        if tag == 'a':
            self.targets.add(dict(attrs).get('href'))


def carries_link(rendered, code):
    """The forge renders the Markdown, so an address in a comment or in code is no link here."""
    links = Links()
    links.feed(rendered)
    links.close()
    return f'https://discord.gg/{code}' in links.targets


def build_request(token, path, accept):
    """The token is an unredirected header: it never travels to another address."""
    request = urllib.request.Request(API + path, headers={
        'Accept': accept,
        'User-Agent': 'readme-invite-check',
        'X-GitHub-Api-Version': '2022-11-28',
    })
    if token:
        request.add_unredirected_header('Authorization', f'Bearer {token}')
    return request


def fetch(opener, token, path, accept, target):
    """Return the body of one API read, None for 404, or raise Unreadable."""
    request = build_request(token, path, accept)
    try:
        with opener.open(request, timeout=TIMEOUT_SECONDS) as response:
            status = response.status
            data = response.read(MAX_RESPONSE_BYTES + 1)
    except urllib.error.HTTPError as error:
        if error.code == 404:
            return None
        raise Unreadable(f'{target}: HTTP {error.code} from {path}') from error
    except (OSError, http.client.HTTPException) as error:
        raise Unreadable(f'{target}: {type(error).__name__} reading {path}: {error}') from error
    if status != 200:
        raise Unreadable(f'{target}: HTTP {status} from {path}')
    if len(data) > MAX_RESPONSE_BYTES:
        raise Unreadable(f'{target}: response exceeds {MAX_RESPONSE_BYTES} bytes')
    return data


def unique_keys(pairs):
    result = dict(pairs)
    if len(result) != len(pairs):
        raise ValueError('duplicate key in JSON object')
    return result


def read_text(path):
    try:
        with path.open('rb') as source:
            data = source.read(MAX_INPUT_BYTES + 1)
        if len(data) > MAX_INPUT_BYTES:
            raise ValueError(f'input exceeds {MAX_INPUT_BYTES} bytes')
        return data.decode('utf-8')
    except (OSError, ValueError) as error:
        raise Unreadable(f'{path}: {error}') from error


def parse_definition(text):
    """Return the hub invite code and the news repositories."""
    try:
        definition = json.loads(text, object_pairs_hook=unique_keys)
        codes = [invite.get('code', '') for invite in definition['invites'] if invite['id'] == 'hub']
        repositories = definition['news']['repositories']
        if len(codes) != 1 or not codes[0] or not CODE.fullmatch(codes[0]):
            raise ValueError('invite "hub" needs exactly one entry with a code')
        if not repositories or len(repositories) > MAX_REPOSITORIES:
            raise ValueError(f'news.repositories needs 1 to {MAX_REPOSITORIES} entries')
        if not all(REPOSITORY.fullmatch(name) for name in repositories):
            raise ValueError('news.repositories entries must be owner/name')
    except (ValueError, KeyError, TypeError, AttributeError) as error:
        raise Unreadable(f'server definition: {type(error).__name__}: {error}') from error
    return codes[0], repositories


def parse_entry(entry, today):
    """Return one validated exception; its error is None while it is in force."""
    if not isinstance(entry, dict) or set(entry) != EXCEPTION_KEYS:
        raise BadException(f'an entry needs exactly the keys {sorted(EXCEPTION_KEYS)}')
    if not all(isinstance(value, str) and value.strip() for value in entry.values()):
        raise BadException('every value must be a non-empty string')
    name = f"{entry['repository']} {entry['path']}"
    if entry['category'] not in INTERVAL_DAYS:
        raise BadException(f'{name}: category must be C or D')
    try:
        added = datetime.date.fromisoformat(entry['added'])
        expires = datetime.date.fromisoformat(entry['expires'])
    except ValueError as error:
        raise BadException(f'{name}: {error}') from error
    days = INTERVAL_DAYS[entry['category']]
    error = None
    if expires - added != datetime.timedelta(days=days):
        error = f"wrong interval: category {entry['category']} expires {days} days after added"
    elif added > today:
        error = f'added {added} is in the future'
    elif today >= expires:
        error = f'expired on {expires}'
    return (entry['repository'], entry['path']), {**entry, 'error': error}


def parse_exceptions(text, today):
    try:
        document = json.loads(text, object_pairs_hook=unique_keys)
    except ValueError as error:
        raise BadException(str(error)) from error
    if (not isinstance(document, dict) or set(document) != {'exceptions'}
            or not isinstance(document['exceptions'], list)):
        raise BadException('the file needs exactly one key, "exceptions", holding a list')
    if len(document['exceptions']) > MAX_EXCEPTIONS:
        raise BadException(f'more than {MAX_EXCEPTIONS} entries')
    result = {}
    for entry in document['exceptions']:
        key, parsed = parse_entry(entry, today)
        if key in result:
            raise BadException(f'{key[0]} {key[1]}: listed twice')
        result[key] = parsed
    return result


def owner_target(read, owner):
    """Return the profile README target of one owner as (key, API path)."""
    data = read(f'/users/{owner}', JSON_TYPE, owner)
    try:
        kind = json.loads(data)['type'] if data is not None else None
    except (ValueError, KeyError, TypeError) as error:
        raise Unreadable(f'{owner}: owner answer has no type') from error
    if kind == 'Organization':
        repository = f'{owner}/.github'
        return (repository, 'profile/README.md'), f'/repos/{repository}/contents/profile/README.md'
    if kind == 'User':
        repository = f'{owner}/{owner}'
        return (repository, 'README.md'), f'/repos/{repository}/readme'
    raise Unreadable(f'{owner}: owner is neither organisation nor user account: {kind}')


def states(read, code, repositories):
    """Return {(repository, path): ok, missing or no profile README}."""
    targets = {(name, 'README.md'): (f'/repos/{name}/readme', 'missing') for name in repositories}
    for owner in dict.fromkeys(name.split('/')[0] for name in repositories):
        key, path = owner_target(read, owner)
        targets.setdefault(key, (path, 'no profile README'))
    result = {}
    for key, (path, absent) in targets.items():
        data = read(path, HTML, ' '.join(key))
        if data is None:
            result[key] = absent
        else:
            found = carries_link(data.decode('utf-8', errors='replace'), code)
            result[key] = 'ok' if found else 'missing'
    return result


def judge(found, exceptions):
    """Apply the exceptions; return the final states and the exception faults."""
    result = dict(found)
    faults = []
    for key, entry in exceptions.items():
        state = found.get(key)
        error = entry['error']
        if state is None:
            error = 'names no target'
        elif state == 'ok':
            error = 'the target now carries the link: remove the entry'
        elif state == 'no profile README':
            error = 'the target has no profile README: remove the entry'
        if error:
            faults.append(f'bad exception: {key[0]} {key[1]}: {error}')
        else:
            result[key] = 'excepted'
    return result, faults


def report(result, faults, exceptions):
    for key, state in result.items():
        note = ''
        if state == 'excepted':
            note = f" (until {exceptions[key]['expires']}: {exceptions[key]['reason']})"
        print(f'{state}: {key[0]} {key[1]}{note}')
    for fault in faults:
        print(fault)
    values = list(result.values())
    counts = ', '.join(f'{values.count(state)} {state}'
                       for state in ('ok', 'missing', 'excepted', 'no profile README'))
    print(f'readme-invite: {len(values)} targets: {counts}; {len(faults)} bad exceptions')
    return 1 if faults or 'missing' in values else 0


def check(definition_text, exceptions_text, read, today):
    try:
        code, repositories = parse_definition(definition_text)
        exceptions = parse_exceptions(exceptions_text, today)
        result, faults = judge(states(read, code, repositories), exceptions)
    except BadException as error:
        print(f'bad exception: {error}')
        return 1
    except Unreadable as error:
        print(f'readme-invite: unreadable: {error}', file=sys.stderr)
        return 2
    return report(result, faults, exceptions)


def check_inputs(definition_text, exceptions_text, today):
    """Judge the two files of this repository alone, without a request."""
    try:
        parse_definition(definition_text)
        exceptions = parse_exceptions(exceptions_text, today)
    except (BadException, Unreadable) as error:
        print(f'readme-invite: bad input: {error}')
        return 1
    faults = [f"bad exception: {key[0]} {key[1]}: {entry['error']}"
              for key, entry in exceptions.items() if entry['error']]
    for fault in faults:
        print(fault)
    print(f'readme-invite inputs: {len(exceptions)} exceptions, {len(faults)} bad')
    return 1 if faults else 0


def forge_opener():
    return urllib.request.build_opener(NoRedirect)


def reader(opener, token):
    return lambda path, accept, target: fetch(opener, token, path, accept, target)


class StubResponse(io.BytesIO):
    status = 200


class StubForge:
    """Stand in for the URL opener: a path maps to a body, a status or an error."""

    def __init__(self, answers):
        self.answers = answers

    def open(self, request, timeout):
        answer = self.answers.get(request.full_url.removeprefix(API), 404)
        if isinstance(answer, BaseException):
            raise answer
        if isinstance(answer, int):
            raise urllib.error.HTTPError(request.full_url, answer, 'planted', {}, None)
        return StubResponse(answer)


LINKED = b'<p><a href="https://discord.gg/abc123" rel="nofollow">Discord</a></p>'
PLAIN = b'<p>No invite here.</p>'
ORG = '/repos/org/.github/contents/profile/README.md'
USER = '/repos/person/person/readme'
TOOL = '/repos/org/tool/readme'
APP = '/repos/person/app/readme'
TODAY = datetime.date(2030, 1, 5)


def planted_answers(changes):
    answers = {
        '/users/org': b'{"type": "Organization"}',
        '/users/person': b'{"type": "User"}',
        ORG: LINKED, USER: LINKED, TOOL: LINKED, APP: LINKED,
    }
    return {**answers, **changes}


def planted_definition(code='abc123'):
    return json.dumps({'invites': [{'id': 'hub', 'code': code}],
                       'news': {'repositories': ['org/tool', 'person/app']}})


def planted_exceptions(**changes):
    entry = {'repository': 'org/tool', 'path': 'README.md', 'reason': 'planted',
             'category': 'C', 'added': '2030-01-01', 'expires': '2030-01-11', **changes}
    return json.dumps({'exceptions': [entry]})


def link_cases():
    """Cases as (name, forge changes, exit code, expected output fragment)."""
    missing = 'missing: org/tool README.md'
    return [
        ('link present', {}, 0, '4 targets: 4 ok, 0 missing'),
        ('link missing', {TOOL: PLAIN}, 1, missing),
        ('address in code', {TOOL: b'<pre>https://discord.gg/abc123</pre>'}, 1, missing),
        ('link in comment', {TOOL: b'<!-- ' + LINKED + b' -->'}, 1, missing),
        ('image source', {TOOL: b'<img src="https://discord.gg/abc123">'}, 1, missing),
        ('longer code', {TOOL: LINKED.replace(b'abc123', b'abc123x')}, 1, missing),
        ('address as parameter', {TOOL: LINKED.replace(b'https:', b'https://a.example/?u=https:')},
         1, missing),
        ('organisation profile', {ORG: PLAIN}, 1, 'missing: org/.github profile/README.md'),
        ('user profile', {USER: PLAIN}, 1, 'missing: person/person README.md'),
        ('organisation profile 404', {ORG: 404}, 0, 'no profile README: org/.github'),
        ('user profile 404', {USER: 404}, 0, 'no profile README: person/person'),
        ('repository 404', {TOOL: 404}, 1, missing),
        ('repository 403', {TOOL: 403}, 2, 'org/tool README.md: HTTP 403'),
        ('profile 500', {ORG: 500}, 2, 'org/.github profile/README.md: HTTP 500'),
        ('owner 404', {'/users/org': 404}, 2, 'org: owner is neither'),
        ('owner 403', {'/users/org': 403}, 2, 'org: HTTP 403'),
        ('redirect', {TOOL: 301}, 2, 'HTTP 301'),
        ('timeout', {TOOL: TimeoutError('planted')}, 2, 'org/tool README.md: TimeoutError'),
        ('network', {TOOL: urllib.error.URLError('planted')}, 2, 'URLError'),
        ('oversize', {TOOL: b'x' * (MAX_RESPONSE_BYTES + 1)}, 2, 'response exceeds'),
    ]


def exception_cases():
    """Cases as (name, exceptions text, forge changes, exit code, expected fragment)."""
    gap = {TOOL: PLAIN}
    valid = json.loads(planted_exceptions())
    twice = json.dumps({'exceptions': valid['exceptions'] * 2})
    return [
        ('valid', planted_exceptions(), gap, 0, 'excepted: org/tool README.md'),
        ('valid on 404', planted_exceptions(), {TOOL: 404}, 0, 'excepted: org/tool'),
        ('valid category D', planted_exceptions(category='D', expires='2030-05-01'), gap, 0,
         'excepted: org/tool'),
        ('unknown key', planted_exceptions(owner='x'), gap, 1, 'exactly the keys'),
        ('unknown top key', json.dumps({**valid, 'note': 'x'}), gap, 1, 'exactly one key'),
        ('empty reason', planted_exceptions(reason=' '), gap, 1, 'non-empty string'),
        ('category A', planted_exceptions(category='A'), gap, 1, 'category must be C or D'),
        ('wrong interval', planted_exceptions(expires='2030-01-12'), gap, 1, 'wrong interval'),
        ('expires today', planted_exceptions(added='2029-12-26', expires='2030-01-05'), gap, 1,
         'expired on 2030-01-05'),
        ('last day', planted_exceptions(added='2029-12-27', expires='2030-01-06'), gap, 0,
         'excepted: org/tool'),
        ('future', planted_exceptions(added='2030-01-06', expires='2030-01-16'), gap, 1,
         'in the future'),
        ('no target', planted_exceptions(repository='org/other'), {}, 1, 'names no target'),
        ('link now present', planted_exceptions(), {}, 1, 'now carries the link'),
        ('listed twice', twice, gap, 1, 'listed twice'),
        ('duplicate key', '{"exceptions": [], "exceptions": []}', gap, 1, 'duplicate key'),
    ]


def planted_cases():
    """Cases as (name, definition, exceptions, forge changes, exit code, fragment)."""
    none = '{"exceptions": []}'
    planted = [(name, planted_definition(), none, changes, status, text)
               for name, changes, status, text in link_cases()]
    planted += [(name, planted_definition(), exceptions, changes, status, text)
                for name, exceptions, changes, status, text in exception_cases()]
    planted.append(('empty code', planted_definition(''), none, {}, 2, 'with a code'))
    planted.append(('absent invite', '{"invites": [], "news": {"repositories": ["a/b"]}}',
                    none, {}, 2, 'with a code'))
    return planted


def input_cases():
    """Cases as (name, definition, exceptions, exit code, expected fragment)."""
    good = planted_definition()
    return [
        ('inputs valid', good, planted_exceptions(), 0, '1 exceptions, 0 bad'),
        ('inputs wrong interval', good, planted_exceptions(expires='2030-01-12'), 1,
         'wrong interval'),
        ('inputs unknown key', good, planted_exceptions(owner='x'), 1, 'exactly the keys'),
        ('inputs empty code', planted_definition(''), planted_exceptions(), 1, 'with a code'),
    ]


def transport_failures():
    """Replay the two guards that keep the token on the API host."""
    request = build_request('planted', '/users/org', JSON_TYPE)
    failures = []
    if 'Authorization' in request.headers or 'Authorization' not in request.unredirected_hdrs:
        failures.append('the token is not an unredirected header')
    if not any(isinstance(handler, NoRedirect) for handler in forge_opener().handlers):
        failures.append('the opener does not use NoRedirect')
    if NoRedirect().redirect_request(request, None, 301, '', {}, API) is not None:
        failures.append('a redirect is followed')
    return failures


def self_test():
    planted = planted_cases()
    transport = transport_failures()
    failures = len(transport)
    for fault in transport:
        print(f'readme-invite self-test: {fault}')
    for name, definition, exceptions, expected, fragment in input_cases():
        output = io.StringIO()
        with contextlib.redirect_stdout(output):
            status = check_inputs(definition, exceptions, TODAY)
        if status != expected or fragment not in output.getvalue():
            print(f'readme-invite self-test: {name} failed: expected {expected} with '
                  f'{fragment!r}, got {status}:\n{output.getvalue()}')
            failures += 1
    for name, definition, exceptions, changes, expected, fragment in planted:
        output = io.StringIO()
        with contextlib.redirect_stdout(output), contextlib.redirect_stderr(output):
            status = check(definition, exceptions,
                           reader(StubForge(planted_answers(changes)), ''), TODAY)
        if status != expected or fragment not in output.getvalue():
            print(f'readme-invite self-test: {name} failed: expected {expected} with '
                  f'{fragment!r}, got {status}:\n{output.getvalue()}')
            failures += 1
    if failures:
        return 1
    print(f'readme-invite self-test: {len(planted) + len(input_cases())} cases behaved as required')
    return 0


def main(arguments=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--self-test', action='store_true')
    parser.add_argument('--inputs-only', action='store_true',
                        help='judge the definition and the exceptions, send no request')
    parser.add_argument('--definition', type=Path, default=DEFAULT_DEFINITION)
    parser.add_argument('--exceptions', type=Path, default=DEFAULT_EXCEPTIONS)
    options = parser.parse_args(arguments)
    if options.self_test:
        return self_test()
    try:
        definition = read_text(options.definition)
        exceptions = read_text(options.exceptions)
    except Unreadable as error:
        print(f'readme-invite: unreadable: {error}', file=sys.stderr)
        return 2
    today = datetime.datetime.now(datetime.UTC).date()
    if options.inputs_only:
        return check_inputs(definition, exceptions, today)
    opener = forge_opener()
    return check(definition, exceptions,
                 reader(opener, os.environ.get('GITHUB_TOKEN', '')), today)


if __name__ == '__main__':
    sys.exit(main())
