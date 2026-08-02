package awp

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type InitOptions struct {
	Providers []string
	Force     bool
}

func (p *Project) Init(opts InitOptions) error {
	if _, err := os.Stat(p.Path(".ai/MANIFEST.yaml")); err == nil && !opts.Force {
		return fmt.Errorf("RepoRelay is already initialized; use --force only when replacement is intentional")
	}
	for _, dir := range []string{".ai/decisions", ".ai/history/sessions"} {
		if err := os.MkdirAll(p.Path(dir), 0o755); err != nil {
			return err
		}
	}
	manifest := DefaultManifest()
	config := DefaultConfig()
	seen := map[string]bool{}
	for _, raw := range opts.Providers {
		id := strings.ToLower(strings.TrimSpace(raw))
		if !validProviderID(id) {
			return fmt.Errorf("invalid provider ID %q", raw)
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		name, known := ProviderFile(id)
		if !known {
			name = strings.ToUpper(id) + ".md"
		}
		config.Providers[id] = Provider{Enabled: true, InstructionFile: name}
		if err := p.Write(name, []byte(ProviderTemplate(id)), !opts.Force); err != nil {
			return err
		}
	}
	if err := p.Save(".ai/MANIFEST.yaml", manifest); err != nil {
		return err
	}
	if err := p.Save(".ai/config.yaml", config); err != nil {
		return err
	}
	if err := p.Save(".ai/STATUS.yaml", DefaultStatus()); err != nil {
		return err
	}
	if err := p.Save(".ai/TASKS.yaml", TaskList{Tasks: []Task{}}); err != nil {
		return err
	}
	for rel, body := range map[string]string{".ai/PROJECT.md": ProjectTemplate, ".ai/RULES.md": RulesTemplate, ".ai/ARCHITECTURE.md": ArchitectureTemplate, ".ai/HANDOFF.md": InitialHandoff} {
		if err := p.Write(rel, []byte(body), !opts.Force); err != nil {
			return err
		}
	}
	if err := p.Write(".ai/history/events.jsonl", nil, !opts.Force); err != nil {
		return err
	}
	_ = p.AppendEvent(Event{Time: Now(), Type: "project.initialized", Data: map[string]any{"providers": opts.Providers}})
	return nil
}

func FindRoot(start string) (string, error) {
	abs, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	for dir := abs; ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, ".ai", "MANIFEST.yaml")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
	}
	return "", fmt.Errorf("not inside an initialized RepoRelay project")
}
