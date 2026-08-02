package awp

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

type Project struct{ Root string }

func Open(root string) (*Project, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	return &Project{Root: abs}, nil
}

func (p *Project) Path(rel string) string { return filepath.Join(p.Root, filepath.FromSlash(rel)) }

func (p *Project) Load(rel string, out any) error {
	b, err := os.ReadFile(p.Path(rel))
	if err != nil {
		return fmt.Errorf("read %s: %w", rel, err)
	}
	if err := json.Unmarshal(b, out); err != nil {
		return fmt.Errorf("parse %s: %w", rel, err)
	}
	return nil
}

func (p *Project) Save(rel string, value any) error {
	b, err := Encode(value)
	if err != nil {
		return fmt.Errorf("encode %s: %w", rel, err)
	}
	return p.Write(rel, b, false)
}

func Encode(value any) ([]byte, error) {
	b, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// Apply writes a related set of files as one recoverable transaction. Files
// already replaced are restored if a later write fails.
func (p *Project) Apply(files map[string][]byte) error {
	keys := make([]string, 0, len(files))
	for key := range files {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	type previous struct {
		data    []byte
		existed bool
	}
	old := map[string]previous{}
	for _, key := range keys {
		data, err := os.ReadFile(p.Path(key))
		if err == nil {
			old[key] = previous{data: data, existed: true}
		} else if errors.Is(err, os.ErrNotExist) {
			old[key] = previous{}
		} else {
			return err
		}
	}
	written := []string{}
	for _, key := range keys {
		if err := p.Write(key, files[key], false); err != nil {
			for i := len(written) - 1; i >= 0; i-- {
				prev := old[written[i]]
				if prev.existed {
					_ = p.Write(written[i], prev.data, false)
				} else {
					_ = os.Remove(p.Path(written[i]))
				}
			}
			return err
		}
		written = append(written, key)
	}
	return nil
}

func (p *Project) Write(rel string, data []byte, noClobber bool) error {
	path := p.Path(rel)
	if noClobber {
		if _, err := os.Stat(path); err == nil {
			return fmt.Errorf("refusing to overwrite %s", rel)
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".awp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err = tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

func (p *Project) LoadCore() (Manifest, Config, Status, TaskList, error) {
	var m Manifest
	var c Config
	var s Status
	var t TaskList
	if err := p.Load(".ai/MANIFEST.yaml", &m); err != nil {
		return m, c, s, t, err
	}
	if err := p.Load(".ai/config.yaml", &c); err != nil {
		return m, c, s, t, err
	}
	if err := p.Load(".ai/STATUS.yaml", &s); err != nil {
		return m, c, s, t, err
	}
	if err := p.Load(".ai/TASKS.yaml", &t); err != nil {
		return m, c, s, t, err
	}
	return m, c, s, t, nil
}

func FindTask(tasks *TaskList, id string) (*Task, error) {
	for i := range tasks.Tasks {
		if tasks.Tasks[i].ID == id {
			return &tasks.Tasks[i], nil
		}
	}
	return nil, fmt.Errorf("task %s not found", id)
}
