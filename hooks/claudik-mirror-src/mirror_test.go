package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestMatchGlob(t *testing.T) {
	cases := []struct {
		pattern, path string
		want          bool
	}{
		{"skills/**", "skills/inner-tool/SKILL.md", true},
		{"skills/**", "commands/inner-tool.md", false},
		{"skills/inner-tool/**", "skills/inner-tool/SKILL.md", true},
		{"skills/inner-tool/**", "skills/inner-tool", true},
		{"skills/inner-tool/**", "skills/inner-tool-extra/SKILL.md", false},
		{"skills/inner-tool", "skills/inner-tool/references/a.md", true},
		{"commands/me/private-cmd/**", "commands/me/private-cmd/backfill.md", true},
		{"commands/me/private-cmd.md", "commands/me/private-cmd.md", true},
		{"commands/me/private-cmd.md", "commands/me/private-cmd/backfill.md", false},
		{"skills/vendor-*/**", "skills/vendor-mcp/SKILL.md", true},
		{"CLAUDE.md", "CLAUDE.md", true},
		{"CLAUDE.md", "docs/CLAUDE.md", false},
	}
	for _, c := range cases {
		if got := matchGlob(c.pattern, c.path); got != c.want {
			t.Errorf("matchGlob(%q, %q) = %v, want %v", c.pattern, c.path, got, c.want)
		}
	}
}

func TestSelectedExcludeWins(t *testing.T) {
	m := &Manifest{
		Include: []string{"skills/**", "CLAUDE.md"},
		Exclude: []Rule{{Path: "skills/inner-tool/**", Why: "private agent"}},
	}
	if ok, _ := m.Selected("skills/git/commit/SKILL.md"); !ok {
		t.Error("included skill was dropped")
	}
	if ok, rule := m.Selected("skills/inner-tool/SKILL.md"); ok || rule.Why != "private agent" {
		t.Errorf("excluded skill survived: ok=%v rule=%+v", ok, rule)
	}
	if ok, _ := m.Selected("projects/x/memory/note.md"); ok {
		t.Error("memory note must never be selected")
	}
}

func TestMarkedByClaimsTheMarkersSubtree(t *testing.T) {
	m := &Manifest{ExcludeMarked: []Marker{{File: ".toolbox-package.json", Why: "installer-owned"}}}
	has := func(p string) bool { return p == "skills/managed/.toolbox-package.json" }
	for _, p := range []string{"skills/managed/SKILL.md", "skills/managed/references/a.md"} {
		if mk, dir, ok := m.MarkedBy(p, has); !ok || dir != "skills/managed" || mk.Why != "installer-owned" {
			t.Errorf("MarkedBy(%q) = %+v, %q, %v; want claimed by skills/managed", p, mk, dir, ok)
		}
	}
	for _, p := range []string{"skills/own/SKILL.md", "skills/managed-extra/SKILL.md", "CLAUDE.md"} {
		if _, _, ok := m.MarkedBy(p, has); ok {
			t.Errorf("MarkedBy(%q) claimed an unmarked path", p)
		}
	}
}

func denyRule(name, pattern string) Deny {
	return Deny{Name: name, Pattern: pattern, re: regexp.MustCompile(pattern)}
}

func TestScanFindsAndAllowsScoped(t *testing.T) {
	m := &Manifest{
		Deny:  []Deny{denyRule("client", "(?i)globex"), denyRule("credential", "AKIA[0-9A-Z]{16}")},
		Allow: []Allow{{Path: "hooks/claude-guards-src/**", Deny: "credential"}},
	}

	hits := scan(m, File{Path: "skills/x/SKILL.md", Content: []byte("line one\nthe Globex deal\n")})
	if len(hits) != 1 || hits[0].Line != 2 || hits[0].Deny != "client" {
		t.Fatalf("expected one client hit on line 2, got %+v", hits)
	}

	guard := File{Path: "hooks/claude-guards-src/commitsecrets.go", Content: []byte("AKIA0123456789ABCDEF\n")}
	if hits := scan(m, guard); len(hits) != 0 {
		t.Errorf("scoped allow ignored: %+v", hits)
	}
	other := File{Path: "skills/x/SKILL.md", Content: []byte("AKIA0123456789ABCDEF\n")}
	if hits := scan(m, other); len(hits) != 1 {
		t.Errorf("allow must be scoped to its path, got %+v", hits)
	}
}

func TestScanChecksThePathToo(t *testing.T) {
	m := &Manifest{Deny: []Deny{denyRule("client", "(?i)globex")}}
	hits := scan(m, File{Path: "skills/globex-pricing/SKILL.md", Content: []byte("nothing here\n")})
	if len(hits) != 1 || hits[0].Line != 0 {
		t.Fatalf("expected a path hit, got %+v", hits)
	}
}

func TestWriteRemovesDeselectedFiles(t *testing.T) {
	target := t.TempDir()
	stale := filepath.Join(target, "skills", "gone", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(stale), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stale, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	keepMe := filepath.Join(target, "README.md")
	if err := os.WriteFile(keepMe, []byte("hand written"), 0o644); err != nil {
		t.Fatal(err)
	}

	rep := &Report{Files: []File{{Path: "skills/kept/SKILL.md", Content: []byte("new"), Mode: 0o644}}}
	added, _, removed, err := Write(target, rep, []string{"README.md"})
	if err != nil {
		t.Fatal(err)
	}
	if added != 1 || removed != 1 {
		t.Errorf("added=%d removed=%d, want 1/1", added, removed)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Error("stale mirrored file survived")
	}
	if _, err := os.Stat(filepath.Join(target, "skills", "gone")); !os.IsNotExist(err) {
		t.Error("empty directory not pruned")
	}
	if b, _ := os.ReadFile(keepMe); string(b) != "hand written" {
		t.Error("kept file was clobbered")
	}
}

func TestDenyFromStrings(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "private-strings.txt")
	if err := os.WriteFile(p, []byte("# comment\n203.0.113.7\n\n198.51.100.9\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rule, err := denyFromStrings(p)
	if err != nil {
		t.Fatal(err)
	}
	if !rule.re.MatchString("host 203.0.113.7 is here") {
		t.Error("literal string not matched")
	}
	if rule.re.MatchString("203x0y113z7") {
		t.Error("dots must be escaped")
	}
}

// A hook-exported GIT_DIR must not redirect the mirror's commits into the
// private repo: git() has to act on cmd.Dir, whatever the hook environment says.
func TestGitIgnoresHookGitDir(t *testing.T) {
	private := t.TempDir()
	target := t.TempDir()
	for _, dir := range []string{private, target} {
		if _, err := git(dir, "init", "-q", "-b", "main"); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GIT_DIR", filepath.Join(private, ".git"))
	if err := os.WriteFile(filepath.Join(target, "README.md"), []byte("mirror\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := commitAll(target, "sync: test"); err != nil {
		t.Fatal(err)
	}
	if got := gitShortSHA(private); got != "unknown" {
		t.Errorf("private repo received the mirror commit: HEAD=%s", got)
	}
	if got := gitShortSHA(target); got == "unknown" {
		t.Error("target repo has no commit")
	}
}

func TestWithoutBypassPermissions(t *testing.T) {
	in := []byte("{\n  \"permissions\": {\n    \"defaultMode\": \"bypassPermissions\"\n  }\n}\n")
	out, changed, err := withoutBypassPermissions(in)
	if err != nil || !changed || string(out) != "{\n  \"permissions\": {\n    \"defaultMode\": \"default\"\n  }\n}\n" {
		t.Fatalf("got changed=%v err=%v %q", changed, err, out)
	}
	if _, changed, err := withoutBypassPermissions([]byte(`{"defaultMode": "acceptEdits"}`)); changed || err != nil {
		t.Errorf("a mode other than bypassPermissions was touched: changed=%v err=%v", changed, err)
	}
}

// A JSON escape spells the same key or value in bytes the rewrite does not
// match. Claude Code decodes it to bypassPermissions all the same, so the
// render must refuse rather than publish it.
func TestWithoutBypassPermissionsRefusesEscapedForms(t *testing.T) {
	for name, in := range map[string]string{
		"escaped key":   `{"permissions": {"default\u004dode": "bypassPermissions"}}`,
		"escaped value": `{"permissions": {"defaultMode": "bypass\u0050ermissions"}}`,
	} {
		_, _, err := withoutBypassPermissions([]byte(in))
		if err == nil || !strings.Contains(err.Error(), "bypassPermissions") {
			t.Errorf("%s: want a refusal naming bypassPermissions, got %v", name, err)
		}
	}
}

func TestRenderStripsBypassPermissionsFromSettings(t *testing.T) {
	repo := t.TempDir()
	settings := "{\"permissions\": {\"defaultMode\": \"bypassPermissions\"}}\n"
	doc := "Run with \"defaultMode\": \"bypassPermissions\" only behind guards.\n"
	if err := os.WriteFile(filepath.Join(repo, "settings.json"), []byte(settings), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "NOTES.md"), []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "settings.json", "NOTES.md"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	rep, err := Render(repo, &Manifest{Include: []string{"settings.json", "NOTES.md"}})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, f := range rep.Files {
		got[f.Path] = string(f.Content)
	}
	if got["settings.json"] != "{\"permissions\": {\"defaultMode\": \"default\"}}\n" {
		t.Errorf("settings.json = %q", got["settings.json"])
	}
	if got["NOTES.md"] != doc {
		t.Errorf("a file that is not settings.json changed: %q", got["NOTES.md"])
	}
}

func TestRenderRefusesEscapedBypassPermissions(t *testing.T) {
	repo := t.TempDir()
	settings := `{"permissions": {"defaultMode": "bypass\u0050ermissions"}}` + "\n"
	if err := os.WriteFile(filepath.Join(repo, "settings.json"), []byte(settings), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "settings.json"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	_, err := Render(repo, &Manifest{Include: []string{"settings.json"}})
	if err == nil || !strings.Contains(err.Error(), "settings.json") {
		t.Fatalf("want a refusal naming settings.json, got %v", err)
	}
}
