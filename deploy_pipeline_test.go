package main

import (
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func readRepoFile(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(b)
}

func TestWorkflowActionsPinnedToFullSHA(t *testing.T) {
	usesRe := regexp.MustCompile(`(?m)^\s*(?:-\s*)?uses:\s*(\S+)`)
	shaRe := regexp.MustCompile(`^[^@\s]+@[0-9a-f]{40}$`)

	for _, file := range []string{
		".github/workflows/pr-workflow.yml",
		".github/workflows/prod-workflow.yml",
	} {
		content := readRepoFile(t, file)
		matches := usesRe.FindAllStringSubmatch(content, -1)
		if len(matches) == 0 {
			t.Fatalf("%s: no uses: entries found", file)
		}
		for _, m := range matches {
			if !shaRe.MatchString(m[1]) {
				t.Errorf("%s: action %q is not pinned to a full commit SHA", file, m[1])
			}
		}
	}
}

func TestPRWorkflowSanitizesBranchName(t *testing.T) {
	workflow := readRepoFile(t, ".github/workflows/pr-workflow.yml")

	for _, line := range strings.Split(workflow, "\n") {
		if strings.Contains(line, "target:") && strings.Contains(line, "github.ref_name") {
			t.Errorf("scp target uses raw github.ref_name: %s", strings.TrimSpace(line))
		}
	}
	if !strings.Contains(workflow, "target: /var/www/builds/${{ steps.branch.outputs.name }}/") {
		t.Errorf("pr-workflow target does not use the sanitized branch output")
	}

	script := extractBranchSanitizer(t, workflow)
	if strings.Contains(script, "${{") {
		t.Errorf("sanitizer script interpolates GitHub expressions: %q", script)
	}

	allowed := regexp.MustCompile(`^[A-Za-z0-9._-]+$`)
	cases := []struct {
		in   string
		want string
	}{
		{"feature/ok", "feature-ok"},
		{"feat/x;rm -rf /", "feat-x-rm--rf--"},
		{"../../etc", "..-..-etc"},
		{"a b", "a-b"},
		{"$(whoami)", "--whoami-"},
		{"`id`", "-id-"},
		{"a&b|c", "a-b-c"},
		{`"; touch /tmp/pwn; "`, "---touch--tmp-pwn---"},
	}

	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "github_output")
			cmd := exec.Command("bash", "-c", script)
			cmd.Env = append(os.Environ(), "BRANCH_NAME="+tc.in, "GITHUB_OUTPUT="+out)
			if b, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("sanitize %q: %v\n%s", tc.in, err, b)
			}
			gotBytes, err := os.ReadFile(out)
			if err != nil {
				t.Fatalf("read GITHUB_OUTPUT: %v", err)
			}
			got := strings.TrimSpace(string(gotBytes))
			if want := "name=" + tc.want; got != want {
				t.Fatalf("GITHUB_OUTPUT = %q, want %q", got, want)
			}
			name := strings.TrimPrefix(got, "name=")
			if !allowed.MatchString(name) {
				t.Fatalf("sanitized name %q contains disallowed characters", name)
			}
			dest := path.Clean("/var/www/builds/" + name)
			if !strings.HasPrefix(dest, "/var/www/builds/") {
				t.Fatalf("sanitized name %q escapes /var/www/builds/ (dest %q)", name, dest)
			}
		})
	}
}

func extractBranchSanitizer(t *testing.T, workflow string) string {
	t.Helper()
	lines := strings.Split(workflow, "\n")

	envLine := -1
	for i, line := range lines {
		if strings.Contains(line, "BRANCH_NAME: ${{ github.ref_name }}") {
			envLine = i
			break
		}
	}
	if envLine == -1 {
		t.Fatal("pr-workflow has no step receiving github.ref_name through the BRANCH_NAME env var")
	}

	for i := envLine + 1; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed != "run: |" {
			continue
		}
		runIndent := len(lines[i]) - len(strings.TrimLeft(lines[i], " "))
		var block []string
		for j := i + 1; j < len(lines); j++ {
			if strings.TrimSpace(lines[j]) == "" {
				block = append(block, "")
				continue
			}
			indent := len(lines[j]) - len(strings.TrimLeft(lines[j], " "))
			if indent <= runIndent {
				break
			}
			block = append(block, lines[j])
		}
		return dedent(block)
	}
	t.Fatal("no run block found after the BRANCH_NAME env var")
	return ""
}

func dedent(lines []string) string {
	minIndent := -1
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if minIndent == -1 || indent < minIndent {
			minIndent = indent
		}
	}
	if minIndent < 0 {
		return ""
	}
	for i, line := range lines {
		if len(line) >= minIndent {
			lines[i] = line[minIndent:]
		}
	}
	return strings.Join(lines, "\n")
}

func TestMakefileToolsUseModuleGoSum(t *testing.T) {
	makefile := readRepoFile(t, "Makefile")
	if strings.Contains(makefile, "templ@") || strings.Contains(makefile, "golangci-lint@") {
		t.Errorf("Makefile bypasses go.sum with an @version tool install")
	}
	for _, want := range []string{
		"go run github.com/a-h/templ/cmd/templ generate",
		"go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint run ./...",
	} {
		if !strings.Contains(makefile, want) {
			t.Errorf("Makefile missing %q", want)
		}
	}

	tools := readRepoFile(t, "tools.go")
	for _, want := range []string{
		"//go:build tools",
		`_ "github.com/a-h/templ/cmd/templ"`,
		`_ "github.com/golangci/golangci-lint/v2/cmd/golangci-lint"`,
	} {
		if !strings.Contains(tools, want) {
			t.Errorf("tools.go missing %q", want)
		}
	}

	goMod := readRepoFile(t, "go.mod")
	for _, want := range []string{
		"github.com/a-h/templ v0.3.819",
		"github.com/golangci/golangci-lint/v2 v2.1.6",
	} {
		if !strings.Contains(goMod, want) {
			t.Errorf("go.mod missing %q", want)
		}
	}
}
