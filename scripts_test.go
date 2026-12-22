package main

import (
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func stripShellComments(script string) string {
	var lines []string
	for _, line := range strings.Split(script, "\n") {
		if idx := strings.Index(line, "#"); idx >= 0 {
			line = line[:idx]
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

func firstLineIndex(t *testing.T, re *regexp.Regexp, code, desc string) int {
	t.Helper()
	loc := re.FindStringIndex(code)
	if loc == nil {
		t.Fatalf("scripts/appd: missing %s", desc)
	}
	return loc[0]
}

func extractDaemonFlags(t *testing.T, code string) string {
	t.Helper()
	re := regexp.MustCompile(`(?m)^\s*daemon_flags=(?:"([^"]*)"|'([^']*)'|([^\s#]+))\s*$`)
	m := re.FindStringSubmatch(code)
	if m == nil {
		t.Fatal("scripts/appd: missing daemon_flags")
	}
	for _, group := range m[1:] {
		if group != "" {
			return group
		}
	}
	return ""
}

// kshFunctionBody returns the text between the braces of the function whose
// definition starts at startIdx, respecting nested brace pairs.
func kshFunctionBody(code string, startIdx int) string {
	open := strings.IndexByte(code[startIdx:], '{')
	if open < 0 {
		return ""
	}
	open += startIdx
	depth := 0
	for i := open; i < len(code); i++ {
		switch code[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return code[open+1 : i]
			}
		}
	}
	return code[open+1:]
}

func firstAvailableShell(names ...string) (string, error) {
	for _, name := range names {
		if path, err := exec.LookPath(name); err == nil {
			return path, nil
		}
	}
	return "", fmt.Errorf("none of %s found on PATH", strings.Join(names, ", "))
}

func TestOpenBSDServiceDropsPrivileges(t *testing.T) {
	appd := readRepoFile(t, "scripts/appd")
	code := stripShellComments(appd)

	if !regexp.MustCompile(`(?m)^\s*daemon="/var/www/server"\s*$`).MatchString(appd) {
		t.Errorf("scripts/appd must keep daemon=/var/www/server")
	}
	if !regexp.MustCompile(`(?m)^\s*daemon_execdir="/var/www"\s*$`).MatchString(appd) {
		t.Errorf("scripts/appd must keep daemon_execdir=/var/www")
	}
	if !regexp.MustCompile(`(?m)^\s*daemon_user=(?:"www"|www)\s*$`).MatchString(appd) {
		t.Errorf("scripts/appd must set daemon_user=www to drop privileges")
	}
	for _, flag := range []string{"rc_bg=YES", "rc_reload=NO", "rc_restart=YES"} {
		if !regexp.MustCompile(`(?m)^\s*` + flag + `\s*$`).MatchString(appd) {
			t.Errorf("scripts/appd must set %s", flag)
		}
	}
	if !regexp.MustCompile(`(?m)^\s*\.\s+/etc/rc\.d/rc\.subr\s*$`).MatchString(appd) {
		t.Errorf("scripts/appd must source /etc/rc.d/rc.subr")
	}
	if !regexp.MustCompile(`(?m)^\s*rc_cmd\s+\$1\s*$`).MatchString(appd) {
		t.Errorf("scripts/appd must dispatch with rc_cmd $1")
	}

	// daemon_user must be assigned before rc.subr takes effect and before
	// rc_cmd dispatches, and must not be reassigned later (e.g. to root).
	userIdx := firstLineIndex(t, regexp.MustCompile(`(?m)^\s*daemon_user=(?:"www"|www)\s*$`), code, "daemon_user=www")
	subrIdx := firstLineIndex(t, regexp.MustCompile(`(?m)^\s*\.\s+/etc/rc\.d/rc\.subr\s*$`), code, ". /etc/rc.d/rc.subr")
	rcCmdIdx := firstLineIndex(t, regexp.MustCompile(`(?m)^\s*rc_cmd\s+\$1\s*$`), code, "rc_cmd $1")
	if userIdx >= subrIdx {
		t.Errorf("daemon_user=www must appear before sourcing /etc/rc.d/rc.subr")
	}
	if userIdx >= rcCmdIdx {
		t.Errorf("daemon_user=www must appear before rc_cmd $1")
	}
	assignments := regexp.MustCompile(`(?m)^\s*daemon_user=`).FindAllStringIndex(code, -1)
	if len(assignments) != 1 {
		t.Errorf("scripts/appd has %d daemon_user assignments, want exactly one (www)", len(assignments))
	}

	// daemon_flags must bind an unprivileged loopback address, not :80.
	flags := extractDaemonFlags(t, code)
	if !strings.Contains(flags, "-addr 127.0.0.1:8080") {
		t.Errorf("scripts/appd daemon_flags = %q, must include -addr 127.0.0.1:8080", flags)
	}

	// No root direct-exec path: the daemon must never be started with a bare
	// "$daemon &", quoted "$daemon" &, literal "/var/www/server &", or via
	// exec outside rc.subr's privilege-dropping rc_exec.
	bgRe := regexp.MustCompile(`(?m)(?:\$\{?daemon\}?|/var/www/server)["']*[ \t]*&`)
	if bgRe.MatchString(code) {
		t.Errorf("scripts/appd directly execs the daemon in the background instead of using rc_exec")
	}
	execRe := regexp.MustCompile(`(?m)\bexec\b[^#\n]*(?:\$\{?daemon\}?|/var/www/server)(?:[^\w]|$)`)
	if execRe.MatchString(code) {
		t.Errorf("scripts/appd directly execs the daemon instead of using rc_exec")
	}

	// Either rc.subr's default rc_start (rc_exec) is used, or a custom
	// rc_start exists (either POSIX `rc_start() {` or ksh `function rc_start {`)
	// and delegates to rc_exec. A custom rc_start without rc_exec is a root
	// direct-exec path.
	customStartRe := regexp.MustCompile(`(?m)^\s*(?:function\s+)?rc_start\s*(?:\(\s*\))?\s*\{`)
	if loc := customStartRe.FindStringIndex(code); loc != nil {
		body := kshFunctionBody(code, loc[0])
		if !regexp.MustCompile(`\brc_exec\b`).MatchString(body) {
			t.Errorf("scripts/appd defines rc_start without rc_exec; privileges would not drop")
		}
	}

	// Syntax check: prefer ksh, fall back to sh -n; skip only if neither
	// shell exists on PATH.
	shell, err := firstAvailableShell("ksh", "sh")
	if err != nil {
		t.Skipf("no ksh or sh available for syntax check: %v", err)
	}
	if out, err := exec.Command(shell, "-n", "scripts/appd").CombinedOutput(); err != nil {
		t.Errorf("%s -n scripts/appd: %v\n%s", shell, err, out)
	}
}

func TestAppdDaemonFlagsAreValidForBinary(t *testing.T) {
	appd := readRepoFile(t, "scripts/appd")
	code := stripShellComments(appd)
	flags := extractDaemonFlags(t, code)

	fields := strings.Fields(flags)
	addrIdx := -1
	for i, f := range fields {
		if f == "-addr" {
			addrIdx = i
			break
		}
	}
	if addrIdx < 0 || addrIdx+1 >= len(fields) {
		t.Fatalf("scripts/appd daemon_flags = %q, want -addr <host:port>", flags)
	}
	addr := fields[addrIdx+1]
	host, portStr, ok := strings.Cut(addr, ":")
	if !ok || host != "127.0.0.1" {
		t.Errorf("scripts/appd listen address = %q, want loopback 127.0.0.1:<port>", addr)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port <= 1024 {
		t.Errorf("scripts/appd listen port = %q, want unprivileged port > 1024", portStr)
	}

	got, err := parseListenAddr(fields)
	if err != nil {
		t.Fatalf("parseListenAddr(%q) error: %v", fields, err)
	}
	if got != addr {
		t.Errorf("parseListenAddr(%q) = %q, want %q", fields, got, addr)
	}
	if got != "127.0.0.1:8080" {
		t.Errorf("parseListenAddr(%q) = %q, want 127.0.0.1:8080", fields, got)
	}
}

func TestInitObsdInstallsAndEnablesServiceUnchanged(t *testing.T) {
	init := readRepoFile(t, "scripts/init_obsd.sh")
	code := stripShellComments(init)

	if !regexp.MustCompile(`(?m)^\s*RCFILE="appd"\s*$`).MatchString(init) {
		t.Errorf("scripts/init_obsd.sh must keep RCFILE=appd")
	}
	if !regexp.MustCompile(`(?m)^\s*cp\s+"\$RCFILE"\s+/etc/rc\.d/\s*$`).MatchString(init) {
		t.Errorf("scripts/init_obsd.sh must copy appd to /etc/rc.d/")
	}
	if !regexp.MustCompile(`(?m)^\s*chmod\s+755\s+"/etc/rc\.d/\$RCFILE"\s*$`).MatchString(init) {
		t.Errorf("scripts/init_obsd.sh must chmod 755 /etc/rc.d/appd")
	}
	if !regexp.MustCompile(`(?m)^\s*rcctl\s+enable\s+"\$RCFILE"\s*$`).MatchString(init) {
		t.Errorf("scripts/init_obsd.sh must enable the service with rcctl enable appd")
	}

	// The install must copy before chmod before enabling.
	cpLoc := regexp.MustCompile(`(?m)^\s*cp\s+"\$RCFILE"\s+/etc/rc\.d/\s*$`).FindStringIndex(code)
	chmodLoc := regexp.MustCompile(`(?m)^\s*chmod\s+755\s+"/etc/rc\.d/\$RCFILE"\s*$`).FindStringIndex(code)
	rcctlLoc := regexp.MustCompile(`(?m)^\s*rcctl\s+enable\s+"\$RCFILE"\s*$`).FindStringIndex(code)
	if cpLoc == nil || chmodLoc == nil || rcctlLoc == nil {
		t.Fatal("scripts/init_obsd.sh is missing a cp/chmod/rcctl step")
	}
	if cpLoc[0] >= chmodLoc[0] || chmodLoc[0] >= rcctlLoc[0] {
		t.Errorf("scripts/init_obsd.sh must run cp before chmod before rcctl enable")
	}
}
