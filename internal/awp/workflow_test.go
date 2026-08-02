package awp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSerialHandoffWorkflow(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	p, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Init(InitOptions{Providers: []string{"codex", "deepseek"}}); err != nil {
		t.Fatal(err)
	}

	var tasks TaskList
	if err := p.Load(".ai/TASKS.yaml", &tasks); err != nil {
		t.Fatal(err)
	}
	tasks.Tasks = append(tasks.Tasks, Task{ID: "TASK-001", Title: "Implement parser", Status: "planned", Priority: "P1", Role: "developer", Objective: "Implement the parser.", Acceptance: []string{"Parser tests pass."}, Dependencies: []string{}, CreatedAt: Now(), UpdatedAt: Now()})
	if err := p.Save(".ai/TASKS.yaml", tasks); err != nil {
		t.Fatal(err)
	}

	started, err := p.Start(StartOptions{Provider: "codex", Role: "developer", Task: "TASK-001"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Start(StartOptions{Provider: "deepseek", Role: "tester", Task: "TASK-001"}); err == nil {
		t.Fatal("expected second active session to fail")
	}
	context, err := p.Context("", "deepseek", true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(context, started.ID) || !strings.Contains(context, "TASK-001") {
		t.Fatalf("context missing active state:\n%s", context)
	}

	finished, err := p.Finish(FinishOptions{Status: "partial", Summary: "Parser implemented.", Validation: []Validation{{Command: "go test ./...", Result: "passed"}}, Next: []string{"Perform independent review."}, Files: []string{"parser.go"}})
	if err != nil {
		t.Fatal(err)
	}
	if finished.Status != "partial" {
		t.Fatalf("unexpected status %s", finished.Status)
	}
	if _, err := p.Start(StartOptions{Provider: "deepseek", Role: "tester", Task: "TASK-001"}); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Finish(FinishOptions{Status: "completed", Summary: "Independent validation passed.", Validation: []Validation{{Command: "go test ./...", Result: "passed"}}}); err != nil {
		t.Fatal(err)
	}

	var status Status
	if err := p.Load(".ai/STATUS.yaml", &status); err != nil {
		t.Fatal(err)
	}
	if status.ActiveSession != nil || status.LatestSession == nil {
		t.Fatalf("invalid final status: %#v", status)
	}
	handoff, err := os.ReadFile(p.Path(".ai/HANDOFF.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(handoff), "deepseek") || !strings.Contains(string(handoff), "Independent validation passed") {
		t.Fatalf("invalid handoff:\n%s", handoff)
	}
	if findings := p.Check(false); hasError(findings) {
		t.Fatalf("check failed: %#v", findings)
	}
}

func TestFinishValidationRules(t *testing.T) {
	p := initializedProject(t)
	addTask(t, p, "TASK-002")
	if _, err := p.Start(StartOptions{Provider: "codex", Role: "developer", Task: "TASK-002"}); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Finish(FinishOptions{Status: "partial", Summary: "Some work", Reason: "not run"}); err == nil {
		t.Fatal("partial finish without next action should fail")
	}
	if _, err := p.Finish(FinishOptions{Status: "blocked", Summary: "Blocked", Reason: "not run", Next: []string{"Wait"}}); err == nil {
		t.Fatal("blocked finish without blocker should fail")
	}
	if _, err := p.Finish(FinishOptions{Status: "abandoned", Summary: "Stopped", Validation: []Validation{{Command: "check", Result: "passed"}}}); err == nil {
		t.Fatal("abandoned finish without reason should fail")
	}
}

func TestStrictCheckDetectsPlaceholders(t *testing.T) {
	p := initializedProject(t)
	if !hasError(p.Check(true)) {
		t.Fatal("strict check should reject template placeholders")
	}
}

func TestProviderManagement(t *testing.T) {
	p := initializedProject(t)
	if err := p.AddProvider("custom", ".custom/awp.md"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p.Path(".custom/awp.md")); err != nil {
		t.Fatal(err)
	}
	if err := p.DisableProvider("custom"); err != nil {
		t.Fatal(err)
	}
	if err := p.AddProvider("custom", ""); err != nil {
		t.Fatal(err)
	}
	lines, err := p.ProviderLines()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(lines, "\n"), "custom\tenabled\t.custom/awp.md") {
		t.Fatalf("unexpected providers: %v", lines)
	}
	if err := p.AddProvider("escape", "../../outside.md"); err == nil {
		t.Fatal("unsafe provider path should fail")
	}
}

func TestMigrationPreservesLegacyFiles(t *testing.T) {
	root := t.TempDir()
	p, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(p.Path(".ai"), 0o755); err != nil {
		t.Fatal(err)
	}
	legacyManifest := "# AI Workspace Protocol\nversion: \"1.0\"\n"
	if err := os.WriteFile(p.Path(".ai/MANIFEST.yaml"), []byte(legacyManifest), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p.Path(".ai/PROJECT.md"), []byte("# Existing Project\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p.Path("AGENTS.md"), []byte("legacy adapter"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := p.MigrateV01(true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p.Path(".ai/config.yaml")); !os.IsNotExist(err) {
		t.Fatal("dry run changed files")
	}
	if err := p.MigrateV01(false); err != nil {
		t.Fatal(err)
	}
	backup, err := os.ReadFile(p.Path(".ai/legacy-v0.1/MANIFEST.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if string(backup) != legacyManifest {
		t.Fatal("legacy manifest was not preserved")
	}
	project, err := os.ReadFile(p.Path(".ai/PROJECT.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(project) != "# Existing Project\n" {
		t.Fatal("existing project knowledge was overwritten")
	}
	var manifest Manifest
	if err := p.Load(".ai/MANIFEST.yaml", &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.AWPVersion != ProtocolVersion {
		t.Fatalf("unexpected version %s", manifest.AWPVersion)
	}
}

func initializedProject(t *testing.T) *Project {
	t.Helper()
	p, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Init(InitOptions{Providers: []string{"codex"}}); err != nil {
		t.Fatal(err)
	}
	return p
}

func addTask(t *testing.T, p *Project, id string) {
	t.Helper()
	var tasks TaskList
	if err := p.Load(".ai/TASKS.yaml", &tasks); err != nil {
		t.Fatal(err)
	}
	tasks.Tasks = append(tasks.Tasks, Task{ID: id, Title: "Task", Status: "planned", Priority: "P1", Role: "developer", Objective: "Do work", Acceptance: []string{"Done"}, Dependencies: []string{}, CreatedAt: Now(), UpdatedAt: Now()})
	if err := p.Save(".ai/TASKS.yaml", tasks); err != nil {
		t.Fatal(err)
	}
}
