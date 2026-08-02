package awp

import (
	"os"
	"strings"
	"testing"
)

func TestCheckpointAndRecover(t *testing.T) {
	p := initializedProject(t)
	addTask(t, p, "TASK-CP")
	session, err := p.Start(StartOptions{Provider: "codex", Role: "developer", Task: "TASK-CP"})
	if err != nil {
		t.Fatal(err)
	}
	checkpoint, err := p.Checkpoint("Parser is half complete.", "test", []string{"Finish parser."}, []string{"parser.go"})
	if err != nil {
		t.Fatal(err)
	}
	if checkpoint.Source != "test" {
		t.Fatalf("unexpected checkpoint: %#v", checkpoint)
	}
	var stored Session
	if err := p.Load(".ai/history/sessions/"+session.ID+".yaml", &stored); err != nil {
		t.Fatal(err)
	}
	if len(stored.Checkpoints) != 1 || stored.Checkpoints[0].Summary != checkpoint.Summary {
		t.Fatalf("checkpoint not stored: %#v", stored)
	}
	recovered, err := p.Recover("test interruption")
	if err != nil {
		t.Fatal(err)
	}
	if recovered.Status != "partial" || !strings.Contains(recovered.Result.Summary, "test interruption") {
		t.Fatalf("unexpected recovery: %#v", recovered)
	}
}

func TestMachineContextAndEvents(t *testing.T) {
	p := initializedProject(t)
	envelope, err := p.ContextEnvelope("", "codex")
	if err != nil {
		t.Fatal(err)
	}
	if envelope.Protocol != "ai-workspace-protocol" || envelope.Provider != "codex" {
		t.Fatalf("unexpected envelope: %#v", envelope)
	}
	events, err := p.Events()
	if err != nil {
		t.Fatal(err)
	}
	if len(events) == 0 || events[0].Type != "project.initialized" {
		t.Fatalf("unexpected events: %#v", events)
	}
}

func TestInstallIntegrationsPreservesSettings(t *testing.T) {
	p := initializedProject(t)
	if err := os.MkdirAll(p.Path(".gemini"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p.Path(".gemini/settings.json"), []byte("{\"theme\":\"dark\"}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := p.InstallIntegration("gemini"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(p.Path(".gemini/settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.Contains(text, `"theme": "dark"`) || !strings.Contains(text, `"SessionStart"`) || !strings.Contains(text, `reporelay hook`) {
		t.Fatalf("unexpected settings:\n%s", text)
	}
	if _, err := p.InstallIntegration("gemini"); err != nil {
		t.Fatal(err)
	}
	data2, _ := os.ReadFile(p.Path(".gemini/settings.json"))
	if strings.Count(string(data2), "reporelay hook --provider gemini --event session-start") != 1 {
		t.Fatalf("integration is not idempotent:\n%s", data2)
	}
}
