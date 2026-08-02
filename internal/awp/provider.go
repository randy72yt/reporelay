package awp

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func (p *Project) AddProvider(id, instructionFile string) error {
	id = strings.ToLower(strings.TrimSpace(id))
	if !validProviderID(id) {
		return fmt.Errorf("provider ID must use letters, digits, dot, underscore, or hyphen")
	}
	var config Config
	if err := p.Load(".ai/config.yaml", &config); err != nil {
		return err
	}
	if instructionFile == "" {
		if existing, ok := config.Providers[id]; ok && existing.InstructionFile != "" {
			instructionFile = existing.InstructionFile
		} else if known, ok := ProviderFile(id); ok {
			instructionFile = known
		} else {
			instructionFile = strings.ToUpper(id) + ".md"
		}
	}
	if !safeRelativePath(instructionFile) {
		return fmt.Errorf("instruction file must be a safe project-relative path")
	}
	if config.Providers == nil {
		config.Providers = map[string]Provider{}
	}
	config.Providers[id] = Provider{Enabled: true, InstructionFile: instructionFile}
	if _, err := os.Stat(p.Path(instructionFile)); os.IsNotExist(err) {
		if err := p.Write(instructionFile, []byte(ProviderTemplate(id)), true); err != nil {
			return err
		}
	}
	return p.Save(".ai/config.yaml", config)
}

func validProviderID(id string) bool {
	if id == "" {
		return false
	}
	for _, r := range id {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r == '-') {
			return false
		}
	}
	return true
}
func safeRelativePath(path string) bool {
	if path == "" || filepath.IsAbs(path) {
		return false
	}
	clean := filepath.Clean(path)
	return clean != ".." && !strings.HasPrefix(clean, ".."+string(filepath.Separator))
}

func (p *Project) DisableProvider(id string) error {
	id = strings.ToLower(strings.TrimSpace(id))
	var config Config
	if err := p.Load(".ai/config.yaml", &config); err != nil {
		return err
	}
	provider, ok := config.Providers[id]
	if !ok {
		return fmt.Errorf("provider %s is not configured", id)
	}
	provider.Enabled = false
	config.Providers[id] = provider
	return p.Save(".ai/config.yaml", config)
}

func (p *Project) ProviderLines() ([]string, error) {
	var config Config
	if err := p.Load(".ai/config.yaml", &config); err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(config.Providers))
	for id := range config.Providers {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	lines := make([]string, 0, len(ids))
	for _, id := range ids {
		p := config.Providers[id]
		state := "disabled"
		if p.Enabled {
			state = "enabled"
		}
		lines = append(lines, fmt.Sprintf("%s\t%s\t%s", id, state, p.InstructionFile))
	}
	return lines, nil
}
