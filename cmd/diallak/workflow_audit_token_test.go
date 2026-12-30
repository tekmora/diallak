package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const (
	auditCommand = "praetorctl audit"
	gateCommand  = "make verify-all"
)

// The audit runs directly, through the pinned engine wrapper, or as a make target.
var auditRun = regexp.MustCompile(`\b(?:praetorctl|standardsctl|engine\.sh)[ \t]+audit\b|\bmake[ \t](?:[^;&|\n]*[ \t])?(?:audit|verify-all)\b`)

type workflowLine struct {
	number int
	indent int
	text   string
}

// Keep source line numbers while skipping blank lines and comments.
func workflowLines(fileText string) []workflowLine {
	raw := strings.Split(fileText, "\n")
	lines := make([]workflowLine, 0, len(raw))
	for i := 0; i < len(raw); i++ {
		text := strings.TrimSpace(raw[i])
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		indent := len(raw[i]) - len(strings.TrimLeft(raw[i], " "))
		code, _, _ := strings.Cut(text, " #")
		lines = append(lines, workflowLine{i + 1, indent, strings.TrimSpace(code)})
	}
	return lines
}

func workflowTokenEntry(text string) bool {
	key, value, _ := strings.Cut(text, ":")
	switch strings.TrimSpace(key) {
	case "GITHUB_TOKEN", "GH_TOKEN":
		value = strings.Trim(strings.ReplaceAll(value, " ", ""), `"'`)
		return value == "${{github.token}}" || value == "${{secrets.GITHUB_TOKEN}}"
	}
	return false
}

// Only sibling fields of the step can open a run block or an env map.
func workflowStepAudit(step []workflowLine) (runsAudit, hasToken bool) {
	fieldIndent := step[0].indent + len("- ")
	var field string
	envIndent := -1
	separator := "\n"
	var script strings.Builder
	for i := 0; i < len(step); i++ {
		line := step[i]
		text := line.text
		if i == 0 || line.indent == fieldIndent {
			field, text, _ = strings.Cut(strings.TrimPrefix(text, "- "), ":")
			envIndent = -1
		} else if field == "env" && envIndent < 0 {
			envIndent = line.indent
		}
		switch field {
		case "run":
			// A folded block joins its lines into one command.
			if strings.HasPrefix(strings.TrimSpace(text), ">") {
				separator = " "
			}
			script.WriteString(text + separator)
		case "env":
			if line.indent == envIndent && workflowTokenEntry(text) {
				hasToken = true
			}
		}
	}
	return auditRun.MatchString(script.String()), hasToken
}

func workflowAuditStepsWithoutToken(fileText string) (withoutToken []int, auditSteps int) {
	lines := workflowLines(fileText)
	stepIndent := -1
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if line.text == "steps:" && i+1 < len(lines) {
			stepIndent = lines[i+1].indent
			continue
		}
		if line.indent != stepIndent || !strings.HasPrefix(line.text, "- ") {
			stepIndent = -1
			continue
		}
		end := i + 1
		for end < len(lines) && lines[end].indent > stepIndent {
			end++
		}
		runsAudit, hasToken := workflowStepAudit(lines[i:end])
		i = end - 1
		if !runsAudit {
			continue
		}
		auditSteps++
		if !hasToken {
			withoutToken = append(withoutToken, line.number)
		}
	}
	return withoutToken, auditSteps
}

func TestWorkflowAuditToken(t *testing.T) {
	var paths []string
	extensions := []string{"yml", "yaml"}
	for i := 0; i < len(extensions); i++ {
		ext := extensions[i]
		matches, err := filepath.Glob("../../.github/workflows/*." + ext)
		if err != nil {
			t.Fatalf("glob %s: %v", ext, err)
		}
		paths = append(paths, matches...)
	}
	if len(paths) < minWorkflowYAMLFiles || len(paths) > maxWorkflowYAMLFiles {
		t.Fatalf("workflow count %d outside [%d, %d]", len(paths), minWorkflowYAMLFiles, maxWorkflowYAMLFiles)
	}
	total := 0
	for i := 0; i < len(paths); i++ {
		body, err := os.ReadFile(paths[i])
		if err != nil {
			t.Fatalf("read %s: %v", paths[i], err)
		}
		missing, count := workflowAuditStepsWithoutToken(string(body))
		total += count
		for j := 0; j < len(missing); j++ {
			t.Errorf("%s:%d: audit step needs GITHUB_TOKEN or GH_TOKEN in its env", paths[i], missing[j])
		}
	}
	if total < 2 {
		t.Errorf("found %d audit steps across workflows, want at least 2", total)
	}
}

func TestWorkflowAuditStepsWithoutToken(t *testing.T) {
	const (
		audit = "  - run: " + auditCommand + "\n"
		env   = "    env:\n"
		token = "GITHUB_TOKEN: ${{ github.token }}\n"
	)
	cases := []struct {
		name    string
		steps   string
		missing []int
		count   int
	}{
		{"no env", audit, []int{2}, 1},
		{"other env", audit + env + "      MODE: ci", []int{2}, 1},
		{"commented token", audit + env + "      # " + token, []int{2}, 1},
		{"empty token", audit + env + "      GITHUB_TOKEN:", []int{2}, 1},
		{"wrong value", audit + env + "      GH_TOKEN: other", []int{2}, 1},
		{"previous step", "  - run: echo ok\n" + env + "      " + token + audit, []int{5}, 1},
		{"inline audit", audit + env + "      " + token, nil, 1},
		{"block gate", "  - env:\n      GH_TOKEN: ${{ secrets.GITHUB_TOKEN }}\n    run: |\n      " + gateCommand, nil, 1},
		{"commented audit", "  - run: |\n      # " + auditCommand + "\n      echo ok", nil, 0},
		{"trailing comment", "  - run: echo ok # " + auditCommand, nil, 0},
		{"name only", "  - name: " + gateCommand + "\n    run: echo ok", nil, 0},
		{"outside env", audit + "    with:\n      " + token, []int{2}, 1},
		{"nested text", audit + env + "      NOTE: |\n        " + token, []int{2}, 1},
		{"other binary", "  - run: standardsctl audit", []int{2}, 1},
		{"engine wrapper", "  - run: sh .config/lefthook/engine.sh audit", []int{2}, 1},
		{"make audit", "  - run: make audit", []int{2}, 1},
		{"make option", "  - run: make --silent verify-all", []int{2}, 1},
		{"folded gate", "  - run: >-\n      make\n      verify-all", []int{2}, 1},
		{"other make target", "  - run: make verify-lints && echo audit", nil, 0},
		{"separate lines", "  - run: |\n      make build\n      echo audit", nil, 0},
		{"quoted token", audit + env + "      GITHUB_TOKEN: \"${{github.token}}\"", nil, 1},
		{"single-quoted token", audit + env + "      GH_TOKEN: '${{ github.token }}'", nil, 1},
		{"next step", audit + "  - run: echo ok\n" + env + "      " + token, []int{2}, 1},
		{"two jobs", audit + "  other:\n    steps:\n    - run: " + auditCommand, []int{2, 5}, 2},
		{"two steps", audit + "  - run: |\n      " + gateCommand, []int{2, 3}, 2},
	}
	for i := 0; i < len(cases); i++ {
		tc := cases[i]
		t.Run(tc.name, func(t *testing.T) {
			missing, count := workflowAuditStepsWithoutToken("steps:\n" + tc.steps)
			if !slices.Equal(missing, tc.missing) || count != tc.count {
				t.Fatalf("missing %v, count %d, want %v, %d", missing, count, tc.missing, tc.count)
			}
		})
	}
}
