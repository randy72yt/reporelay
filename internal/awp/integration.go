package awp

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type IntegrationResult struct {
	Provider string   `json:"provider"`
	Mode     string   `json:"mode"`
	Files    []string `json:"files"`
}

type hookSpec struct {
	Event   string
	Matcher string
	Command string
	Timeout int
}

func (p *Project) InstallIntegration(provider string) (IntegrationResult, error) {
	provider = strings.ToLower(strings.TrimSpace(provider))
	var settingsPath, mode string
	var specs []hookSpec
	switch provider {
	case "codex":
		settingsPath, mode = ".codex/hooks.json", "native-hooks+skill"
		specs = lifecycleHooks(provider, "PreCompact")
	case "claude":
		settingsPath, mode = ".claude/settings.json", "native-hooks"
		specs = lifecycleHooks(provider, "PreCompact")
	case "gemini":
		settingsPath, mode = ".gemini/settings.json", "native-hooks"
		specs = lifecycleHooks(provider, "PreCompress")
	case "qoder", "deepseek":
		return p.installPortableIntegration(provider)
	default:
		return IntegrationResult{}, fmt.Errorf("no built-in integration for provider %s", provider)
	}
	if err := p.mergeHooks(settingsPath, specs); err != nil {
		return IntegrationResult{}, err
	}
	files := []string{settingsPath}
	if provider == "codex" {
		skill := `.codex/skills/reporelay/SKILL.md`
		if err := p.Write(skill, []byte(CodexSkillTemplate), false); err != nil {
			return IntegrationResult{}, err
		}
		files = append(files, skill)
	}
	return IntegrationResult{Provider: provider, Mode: mode, Files: files}, nil
}

func lifecycleHooks(provider, compactEvent string) []hookSpec {
	timeout := 10
	if provider == "gemini" {
		timeout = 10000
	}
	return []hookSpec{
		{Event: "SessionStart", Command: "reporelay hook --provider " + provider + " --event session-start", Timeout: timeout},
		{Event: compactEvent, Command: "reporelay hook --provider " + provider + " --event checkpoint", Timeout: timeout},
		{Event: "SessionEnd", Command: "reporelay hook --provider " + provider + " --event session-end", Timeout: timeout},
	}
}

func (p *Project) installPortableIntegration(provider string) (IntegrationResult, error) {
	path := ".reporelay/hooks/" + provider + ".sh"
	body := "#!/usr/bin/env sh\n# Portable wrapper for tools without stable project lifecycle hooks.\nexec reporelay hook --provider " + provider + " --event \"${1:-session-start}\"\n"
	if err := p.Write(path, []byte(body), false); err != nil {
		return IntegrationResult{}, err
	}
	if err := os.Chmod(p.Path(path), 0o755); err != nil {
		return IntegrationResult{}, err
	}
	return IntegrationResult{Provider: provider, Mode: "portable-wrapper", Files: []string{path}}, nil
}

func (p *Project) mergeHooks(path string, specs []hookSpec) error {
	root := map[string]any{}
	data, err := os.ReadFile(p.Path(path))
	if err == nil && len(strings.TrimSpace(string(data))) > 0 {
		if err := json.Unmarshal(data, &root); err != nil {
			return fmt.Errorf("parse existing %s: %w", path, err)
		}
	} else if err != nil && !os.IsNotExist(err) {
		return err
	}
	hooks, _ := root["hooks"].(map[string]any)
	if hooks == nil {
		hooks = map[string]any{}
		root["hooks"] = hooks
	}
	for _, spec := range specs {
		groups, _ := hooks[spec.Event].([]any)
		if hasHookCommand(groups, spec.Command) {
			continue
		}
		handler := map[string]any{"type": "command", "command": spec.Command, "timeout": spec.Timeout}
		group := map[string]any{"hooks": []any{handler}}
		if spec.Matcher != "" {
			group["matcher"] = spec.Matcher
		}
		hooks[spec.Event] = append(groups, group)
	}
	encoded, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return err
	}
	return p.Write(path, append(encoded, '\n'), false)
}

func hasHookCommand(groups []any, command string) bool {
	for _, rawGroup := range groups {
		group, _ := rawGroup.(map[string]any)
		handlers, _ := group["hooks"].([]any)
		for _, rawHandler := range handlers {
			handler, _ := rawHandler.(map[string]any)
			if handler["command"] == command {
				return true
			}
		}
	}
	return false
}

func (p *Project) IntegrationStatus() []IntegrationResult {
	checks := []struct{ provider, mode, path string }{
		{"codex", "native-hooks+skill", ".codex/hooks.json"},
		{"claude", "native-hooks", ".claude/settings.json"},
		{"gemini", "native-hooks", ".gemini/settings.json"},
		{"qoder", "portable-wrapper", ".reporelay/hooks/qoder.sh"},
		{"deepseek", "portable-wrapper", ".reporelay/hooks/deepseek.sh"},
	}
	var out []IntegrationResult
	for _, check := range checks {
		if _, err := os.Stat(p.Path(check.path)); err == nil {
			files := []string{filepath.ToSlash(check.path)}
			if check.provider == "codex" {
				if _, err := os.Stat(p.Path(".codex/skills/reporelay/SKILL.md")); err == nil {
					files = append(files, ".codex/skills/reporelay/SKILL.md")
				}
			}
			out = append(out, IntegrationResult{Provider: check.provider, Mode: check.mode, Files: files})
		}
	}
	return out
}

const CodexSkillTemplate = `---
name: reporelay
description: Continue and hand off repository work through RepoRelay with minimal context.
---

# RepoRelay

1. Read the context injected by the RepoRelay SessionStart hook.
2. Discuss exploratory requirements without creating a session.
3. Before implementation, show a Task draft and wait for approval.
4. After approval, create the Task when needed and run reporelay start.
5. Before stopping, validate the work and run reporelay finish.
6. Run reporelay checkpoint before compaction or when work must pause unexpectedly.
`
