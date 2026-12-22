package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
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
			got := runBranchSanitizer(t, script, tc.in)
			if want := "name=" + tc.want + "-" + branchHash(tc.in); got != want {
				t.Fatalf("GITHUB_OUTPUT = %q, want %q", got, want)
			}
			name := strings.TrimPrefix(got, "name=")
			if !allowed.MatchString(name) {
				t.Fatalf("sanitized name %q contains disallowed characters", name)
			}
			if len(name) > 255 {
				t.Fatalf("sanitized name length = %d, want <= 255", len(name))
			}
			dest := path.Clean("/var/www/builds/" + name)
			if !strings.HasPrefix(dest, "/var/www/builds/") {
				t.Fatalf("sanitized name %q escapes /var/www/builds/ (dest %q)", name, dest)
			}
		})
	}
}

func branchHash(branch string) string {
	sum := sha256.Sum256([]byte(branch))
	return hex.EncodeToString(sum[:])[:8]
}

func runBranchSanitizer(t *testing.T, script, branch string) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "github_output")
	cmd := exec.Command("bash", "-c", script)
	cmd.Env = append(os.Environ(), "BRANCH_NAME="+branch, "GITHUB_OUTPUT="+out)
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("sanitize %q: %v\n%s", branch, err, b)
	}
	gotBytes, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("read GITHUB_OUTPUT: %v", err)
	}
	return strings.TrimSpace(string(gotBytes))
}

func runBranchSanitizerWithPATH(t *testing.T, script, branch, pathDir string) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "github_output")
	cmd := exec.Command("bash", "-c", script)
	env := make([]string, 0, len(os.Environ())+3)
	for _, entry := range os.Environ() {
		if strings.HasPrefix(entry, "PATH=") {
			continue
		}
		env = append(env, entry)
	}
	env = append(env, "PATH="+pathDir, "BRANCH_NAME="+branch, "GITHUB_OUTPUT="+out)
	cmd.Env = env
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("sanitize %q: %v\n%s", branch, err, b)
	}
	gotBytes, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("read GITHUB_OUTPUT: %v", err)
	}
	return strings.TrimSpace(string(gotBytes))
}

func TestPRWorkflowSanitizerHashFallback(t *testing.T) {
	workflow := readRepoFile(t, ".github/workflows/pr-workflow.yml")
	script := extractBranchSanitizer(t, workflow)

	const branch = "feature/portable-hash"
	want := "name=feature-portable-hash-" + branchHash(branch)

	cases := []struct {
		name  string
		tools []string
	}{
		{"shasum", []string{"sed", "cut", "shasum"}},
		{"openssl", []string{"sed", "cut", "openssl"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			binDir := t.TempDir()
			for _, tool := range tc.tools {
				resolved, err := exec.LookPath(tool)
				if err != nil {
					t.Skipf("%s unavailable: %v", tool, err)
				}
				if err := os.Symlink(resolved, filepath.Join(binDir, tool)); err != nil {
					t.Fatalf("symlink %s: %v", tool, err)
				}
			}
			if _, err := os.Stat(filepath.Join(binDir, "sha256sum")); err == nil {
				t.Fatal("test PATH unexpectedly contains sha256sum")
			}
			got := runBranchSanitizerWithPATH(t, script, branch, binDir)
			if got != want {
				t.Fatalf("GITHUB_OUTPUT with %s fallback = %q, want %q", tc.name, got, want)
			}
		})
	}
}

func TestPRWorkflowSanitizerTruncatesLongBranchNames(t *testing.T) {
	workflow := readRepoFile(t, ".github/workflows/pr-workflow.yml")
	script := extractBranchSanitizer(t, workflow)

	cases := []struct {
		name string
		in   string
		want string
	}{
		{"300 ascii chars", strings.Repeat("a", 300), strings.Repeat("a", 200)},
		{"247 ascii chars", strings.Repeat("b", 247), strings.Repeat("b", 200)},
		{"long non-ascii bytes", strings.Repeat("é", 150), strings.Repeat("-", 200)},
		{"short non-ascii bytes", "café", "caf--"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := runBranchSanitizer(t, script, tc.in)
			want := "name=" + tc.want + "-" + branchHash(tc.in)
			if got != want {
				t.Fatalf("GITHUB_OUTPUT = %q, want %q", got, want)
			}
			name := strings.TrimPrefix(got, "name=")
			if len(name) > 255 {
				t.Fatalf("sanitized name length = %d, want <= 255", len(name))
			}
			if len(name) != len(tc.want)+9 {
				t.Fatalf("sanitized name length = %d, want %d", len(name), len(tc.want)+9)
			}
		})
	}
}

func TestPRWorkflowSanitizerAvoidsCollisions(t *testing.T) {
	workflow := readRepoFile(t, ".github/workflows/pr-workflow.yml")
	script := extractBranchSanitizer(t, workflow)

	slash := runBranchSanitizer(t, script, "feature/login")
	dash := runBranchSanitizer(t, script, "feature-login")
	if slash == dash {
		t.Fatalf("feature/login and feature-login both sanitize to %q", slash)
	}
	if want := "name=feature-login-" + branchHash("feature/login"); slash != want {
		t.Fatalf("feature/login = %q, want %q", slash, want)
	}
	if want := "name=feature-login-" + branchHash("feature-login"); dash != want {
		t.Fatalf("feature-login = %q, want %q", dash, want)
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

	// Check command lines, not comments: tool invocations must use `go run`
	// without an @version suffix.
	cmdLineRe := regexp.MustCompile(`(?m)^\s*@?go\s+(?:run|install)\s+(\S+)`)
	invocations := cmdLineRe.FindAllStringSubmatch(makefile, -1)
	if len(invocations) == 0 {
		t.Fatal("Makefile has no go run/install invocations")
	}
	for _, m := range invocations {
		if strings.Contains(m[1], "@") {
			t.Errorf("Makefile tool invocation %q uses @version instead of go.mod/go.sum", strings.TrimSpace(m[0]))
		}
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

	// Verify effective module resolution through go list, not just text.
	wantVersions := map[string]string{
		"github.com/a-h/templ":                 "v0.3.819",
		"github.com/golangci/golangci-lint/v2": "v2.1.6",
	}

	listModules := exec.Command("go", "list", "-m", "-json", "github.com/a-h/templ", "github.com/golangci/golangci-lint/v2")
	out, err := listModules.CombinedOutput()
	if err != nil {
		t.Fatalf("go list -m -json: %v\n%s", err, out)
	}
	type listedModule struct {
		Path    string
		Version string
		Replace *struct {
			Path    string
			Version string
		}
	}
	foundVersions := map[string]string{}
	dec := json.NewDecoder(strings.NewReader(string(out)))
	for {
		var m listedModule
		if err := dec.Decode(&m); err != nil {
			if err == io.EOF {
				break
			}
			t.Fatalf("decode go list -m -json: %v\n%s", err, out)
		}
		if m.Replace != nil {
			t.Errorf("module %s is replaced (%+v), want no Replace", m.Path, *m.Replace)
		}
		foundVersions[m.Path] = m.Version
	}
	for mod, want := range wantVersions {
		if got := foundVersions[mod]; got != want {
			t.Errorf("go list -m %s = %q, want %q", mod, got, want)
		}
	}

	listPackages := exec.Command("go", "list", "-f", "{{.ImportPath}}",
		"github.com/a-h/templ/cmd/templ",
		"github.com/golangci/golangci-lint/v2/cmd/golangci-lint",
	)
	out, err = listPackages.CombinedOutput()
	if err != nil {
		t.Fatalf("go list tool packages: %v\n%s", err, out)
	}
	resolved := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		resolved[strings.TrimSpace(line)] = true
	}
	for _, pkg := range []string{
		"github.com/a-h/templ/cmd/templ",
		"github.com/golangci/golangci-lint/v2/cmd/golangci-lint",
	} {
		if !resolved[pkg] {
			t.Errorf("go list did not resolve tool package %q (got %v)", pkg, resolved)
		}
	}

	goSum := readRepoFile(t, "go.sum")
	goSumLines := strings.Split(goSum, "\n")
	for mod, ver := range wantVersions {
		for _, prefix := range []string{
			mod + " " + ver + " h1:",
			mod + " " + ver + "/go.mod h1:",
		} {
			found := false
			for _, line := range goSumLines {
				if strings.HasPrefix(line, prefix) {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("go.sum missing entry for %q", prefix)
			}
		}
	}
}
