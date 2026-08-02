package awp

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

type ContextEnvelope struct {
	Protocol string   `json:"protocol"`
	Version  string   `json:"version"`
	Provider string   `json:"provider,omitempty"`
	Status   Status   `json:"status"`
	Task     *Task    `json:"task,omitempty"`
	Git      GitState `json:"git"`
	Handoff  string   `json:"handoff,omitempty"`
}

type NextEnvelope struct {
	Phase         string   `json:"phase"`
	Task          *Task    `json:"task,omitempty"`
	ActiveSession *string  `json:"active_session"`
	NextActions   []string `json:"next_actions"`
	Blockers      []string `json:"blockers"`
}

func (p *Project) ContextEnvelope(taskID, provider string) (ContextEnvelope, error) {
	_, _, status, tasks, err := p.LoadCore()
	if err != nil {
		return ContextEnvelope{}, err
	}
	if taskID == "" && status.ActiveTask != nil {
		taskID = *status.ActiveTask
	}
	var task *Task
	if taskID != "" {
		found, err := FindTask(&tasks, taskID)
		if err != nil {
			return ContextEnvelope{}, err
		}
		copy := *found
		task = &copy
	}
	handoff, _ := os.ReadFile(p.Path(".ai/HANDOFF.md"))
	return ContextEnvelope{Protocol: "ai-workspace-protocol", Version: ProtocolVersion, Provider: provider, Status: status, Task: task, Git: ReadGit(p.Root), Handoff: string(handoff)}, nil
}

func (p *Project) Next() (NextEnvelope, error) {
	envelope, err := p.ContextEnvelope("", "")
	if err != nil {
		return NextEnvelope{}, err
	}
	return NextEnvelope{Phase: envelope.Status.Phase, Task: envelope.Task, ActiveSession: envelope.Status.ActiveSession, NextActions: nonNil(envelope.Status.NextActions), Blockers: nonNil(envelope.Status.Blockers)}, nil
}

func (p *Project) Checkpoint(summary, source string, next, files []string) (Checkpoint, error) {
	_, _, status, _, err := p.LoadCore()
	if err != nil {
		return Checkpoint{}, err
	}
	if status.ActiveSession == nil {
		return Checkpoint{}, fmt.Errorf("no active session")
	}
	if strings.TrimSpace(summary) == "" {
		return Checkpoint{}, fmt.Errorf("summary is required")
	}
	path := ".ai/history/sessions/" + *status.ActiveSession + ".yaml"
	var session Session
	if err := p.Load(path, &session); err != nil {
		return Checkpoint{}, err
	}
	checkpoint := Checkpoint{CreatedAt: Now(), Summary: strings.TrimSpace(summary), NextActions: nonNil(next), Files: nonNil(files), Source: valueOr(source, "manual")}
	session.Checkpoints = append(session.Checkpoints, checkpoint)
	status.UpdatedAt = checkpoint.CreatedAt
	status.Summary = checkpoint.Summary
	if len(next) > 0 {
		status.NextActions = nonNil(next)
	}
	if len(files) > 0 {
		status.References.Files = nonNil(files)
	}
	if err := p.ApplyEncoded(map[string]any{path: session, ".ai/STATUS.yaml": status}); err != nil {
		return Checkpoint{}, err
	}
	_ = p.AppendEvent(Event{Time: checkpoint.CreatedAt, Type: "session.checkpointed", Provider: session.Provider, Task: session.Task, Session: session.ID, Data: map[string]any{"source": checkpoint.Source, "summary": checkpoint.Summary}})
	return checkpoint, nil
}

func (p *Project) Recover(reason string) (Session, error) {
	if strings.TrimSpace(reason) == "" {
		reason = "previous agent session ended without a final handoff"
	}
	return p.Finish(FinishOptions{Status: "partial", Summary: "Recovered interrupted session: " + reason, Reason: reason, Next: []string{"Review the interrupted work and continue from the latest checkpoint."}})
}

func (p *Project) ApplyEncoded(values map[string]any) error {
	files := make(map[string][]byte, len(values))
	for path, value := range values {
		data, err := Encode(value)
		if err != nil {
			return err
		}
		files[path] = data
	}
	return p.Apply(files)
}

func (p *Project) AppendEvent(event Event) error {
	if event.Time == "" {
		event.Time = Now()
	}
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	path := p.Path(".ai/history/events.jsonl")
	if err := os.MkdirAll(p.Path(".ai/history"), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = file.Write(append(data, '\n'))
	return err
}

func (p *Project) Events() ([]Event, error) {
	file, err := os.Open(p.Path(".ai/history/events.jsonl"))
	if errors.Is(err, os.ErrNotExist) {
		return []Event{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var events []Event
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		if strings.TrimSpace(scanner.Text()) == "" {
			continue
		}
		var event Event
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			return nil, fmt.Errorf("parse event log: %w", err)
		}
		events = append(events, event)
	}
	return events, scanner.Err()
}
