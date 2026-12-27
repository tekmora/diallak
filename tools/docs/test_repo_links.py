# SPDX-FileCopyrightText: 2026 lusoris <lusoris@pm.me>
# SPDX-License-Identifier: EUPL-1.2
"""Tests of the link hook: python3 -m unittest discover -s tools/docs."""

import unittest
from types import SimpleNamespace

from markdown import Markdown
from repo_links import _Links, on_post_page, on_post_template, resolve

FORGE = "https://forge.example/owner/name"
PUBLISHED = frozenset({"index.md", "adr/README.md", "adr/0001-first.md", "guide.md"})
KINDS = {
    "docs/adr": "directory",
    "docs/compliance": "directory",
    "docs/compliance/draft.md": "file",
    "internal/config/config.go": "file",
    "internal": "directory",
    "docs/guide.md": "file",
}


def link(value, page="guide.md"):
    return resolve(value, page, "docs", PUBLISHED, KINDS.get, (FORGE, "main"))


class ResolveTest(unittest.TestCase):
    def test_source_file_goes_to_the_forge(self):
        self.assertEqual(link("../internal/config/config.go#L10"), f"{FORGE}/blob/main/internal/config/config.go#L10")

    def test_source_directory_goes_to_the_forge_tree(self):
        self.assertEqual(link("../../internal/", "adr/0001-first.md"), f"{FORGE}/tree/main/internal")

    def test_unpublished_page_goes_to_the_forge(self):
        self.assertEqual(link("compliance/draft.md"), f"{FORGE}/blob/main/docs/compliance/draft.md")

    def test_directory_with_a_page_goes_to_that_page(self):
        self.assertEqual(link("adr/"), "adr/README.md")
        self.assertEqual(link("./", "adr/0001-first.md"), "README.md")

    def test_published_page_is_unchanged(self):
        self.assertEqual(link("adr/0001-first.md#context"), "adr/0001-first.md#context")

    def test_missing_target_is_unchanged_so_strict_refuses_it(self):
        self.assertEqual(link("../internal/gone.go"), "../internal/gone.go")

    def test_path_out_of_the_repository_is_unchanged(self):
        self.assertEqual(link("../../other/file.md"), "../../other/file.md")

    def test_absolute_links_and_anchors_are_unchanged(self):
        for value in ("https://example.org/a", "#part", "/root", "mailto:a@example.org", "//example.org/x"):
            self.assertEqual(link(value), value)


class LinksTest(unittest.TestCase):
    def test_link_is_rewritten_and_picture_is_not(self):
        renderer = Markdown()
        links = _Links(renderer, SimpleNamespace(rewrite=lambda value: f"{FORGE}/{value}"))
        renderer.treeprocessors.register(links, "links", 0)
        html = renderer.convert("[x](../internal/x.go) ![x](../internal/x.svg)")
        self.assertIn(f'<a href="{FORGE}/../internal/x.go">x</a>', html)
        self.assertIn('src="../internal/x.svg"', html)


class RepositoryFactsTest(unittest.TestCase):
    def test_marker_goes_and_link_stays(self):
        html = '<a href="https://forge.example/o/n" class="md-source" data-md-component="source">o/n</a>'
        wanted = '<a href="https://forge.example/o/n" class="md-source">o/n</a>'
        self.assertEqual(on_post_page(html, page=None, config=None), wanted)
        self.assertEqual(on_post_template(html, template_name="404.html", config=None), wanted)

    def test_other_components_are_unchanged(self):
        html = '<div data-md-component="search"></div>'
        self.assertEqual(on_post_page(html, page=None, config=None), html)

    def test_empty_page_is_unchanged(self):
        self.assertEqual(on_post_page("", page=None, config=None), "")


if __name__ == "__main__":
    unittest.main()
