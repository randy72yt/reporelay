package awp

import (
	"os"
	"strings"
	"testing"
)

func TestStateFilesAreJSONCompatibleYAML(t *testing.T) {
	p := initializedProject(t)
	data, err := os.ReadFile(p.Path(".ai/STATUS.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(strings.TrimSpace(string(data)), "{") {
		t.Fatalf("expected JSON-compatible YAML, got %s", data)
	}
	var status Status
	if err := p.Load(".ai/STATUS.yaml", &status); err != nil {
		t.Fatal(err)
	}
	if status.Phase != "planning" {
		t.Fatalf("unexpected phase %s", status.Phase)
	}
}

func TestInitRefusesOverwrite(t *testing.T) {
	p := initializedProject(t)
	if err := p.Init(InitOptions{}); err == nil {
		t.Fatal("expected init to refuse overwrite")
	}
}

func TestGeneratedAdapterUsesConversationFirstWorkflow(t *testing.T) {
	p := initializedProject(t)
	data, err := os.ReadFile(p.Path("AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := strings.ToLower(string(data))
	for _, expected := range []string{"Do not ask the user to run RepoRelay lifecycle commands", "wait for the user to approve execution", "run reporelay finish automatically"} {
		if !strings.Contains(text, strings.ToLower(expected)) {
			t.Fatalf("adapter missing %q", expected)
		}
	}
}
