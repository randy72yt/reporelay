package awp

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var legacyFiles = []string{"MANIFEST.yaml", "BOOTSTRAP.md", "PROJECT.md", "CURRENT_STATUS.md", "TASKS.md", "DECISIONS.md", "ARCHITECTURE.md", "AI_RULES.md", "HANDOFF.md"}

func (p *Project) MigrationNeeded() (bool, error) {
	b, err := os.ReadFile(p.Path(".ai/MANIFEST.yaml"))
	if err != nil {
		return false, err
	}
	text := string(b)
	return !strings.Contains(text, `"awp_version"`) && (strings.Contains(text, "AI Workspace Protocol") || strings.Contains(text, "version:")), nil
}

func (p *Project) MigrateV01(dryRun bool) error {
	needed, err := p.MigrationNeeded()
	if err != nil {
		return err
	}
	if !needed {
		return fmt.Errorf("project does not require v0.1 migration")
	}
	if dryRun {
		return nil
	}
	backup := p.Path(".ai/legacy-v0.1")
	if _, err := os.Stat(backup); err == nil {
		return fmt.Errorf("migration backup already exists: .ai/legacy-v0.1")
	}
	if err := os.MkdirAll(backup, 0o755); err != nil {
		return err
	}
	for _, name := range legacyFiles {
		src := p.Path(".ai/" + name)
		data, err := os.ReadFile(src)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(backup, name), data, 0o644); err != nil {
			return err
		}
	}
	config := DefaultConfig()
	for id, file := range map[string]string{"codex": "AGENTS.md", "qoder": "QODER.md", "deepseek": "DEEPSEEK.md", "claude": "CLAUDE.md", "gemini": "GEMINI.md"} {
		if _, err := os.Stat(p.Path(file)); err == nil {
			config.Providers[id] = Provider{Enabled: true, InstructionFile: file}
		}
	}
	// Preserve projects initialized before the provider name was corrected to Qoder.
	if _, err := os.Stat(p.Path("QWEN.md")); err == nil {
		config.Providers["qoder"] = Provider{Enabled: true, InstructionFile: "QWEN.md"}
	}
	if err := os.MkdirAll(p.Path(".ai/decisions"), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(p.Path(".ai/history/sessions"), 0o755); err != nil {
		return err
	}
	if err := p.Save(".ai/MANIFEST.yaml", DefaultManifest()); err != nil {
		return err
	}
	if err := p.Save(".ai/config.yaml", config); err != nil {
		return err
	}
	status := DefaultStatus()
	status.Summary = "Migrated from AWP v0.1; review preserved legacy state."
	status.NextActions = []string{"Review .ai/legacy-v0.1 and create current tasks."}
	status.References.Files = []string{".ai/legacy-v0.1"}
	if err := p.Save(".ai/STATUS.yaml", status); err != nil {
		return err
	}
	if err := p.Save(".ai/TASKS.yaml", TaskList{Tasks: []Task{}}); err != nil {
		return err
	}
	if _, err := os.Stat(p.Path(".ai/RULES.md")); os.IsNotExist(err) {
		if data, readErr := os.ReadFile(p.Path(".ai/AI_RULES.md")); readErr == nil {
			if err := p.Write(".ai/RULES.md", data, true); err != nil {
				return err
			}
		} else if err := p.Write(".ai/RULES.md", []byte(RulesTemplate), true); err != nil {
			return err
		}
	}
	for rel, body := range map[string]string{".ai/PROJECT.md": ProjectTemplate, ".ai/ARCHITECTURE.md": ArchitectureTemplate, ".ai/HANDOFF.md": InitialHandoff} {
		if _, err := os.Stat(p.Path(rel)); os.IsNotExist(err) {
			if err := p.Write(rel, []byte(body), true); err != nil {
				return err
			}
		}
	}
	return nil
}
