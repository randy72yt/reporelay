package awp

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Finding struct{ Level, Message string }

func (p *Project) Check(strict bool) []Finding {
	var out []Finding
	required := []string{".ai/MANIFEST.yaml", ".ai/config.yaml", ".ai/PROJECT.md", ".ai/RULES.md", ".ai/ARCHITECTURE.md", ".ai/STATUS.yaml", ".ai/TASKS.yaml", ".ai/HANDOFF.md", ".ai/decisions", ".ai/history/sessions"}
	for _, rel := range required {
		if _, err := os.Stat(p.Path(rel)); err != nil {
			out = append(out, Finding{"error", fmt.Sprintf("missing %s", rel)})
		}
	}
	if hasError(out) {
		return out
	}
	m, c, s, tasks, err := p.LoadCore()
	if err != nil {
		return append(out, Finding{"error", err.Error()})
	}
	if _, err := os.Stat(p.Path(".ai/history/events.jsonl")); os.IsNotExist(err) {
		out = append(out, Finding{"warning", "missing .ai/history/events.jsonl; it will be created on the next lifecycle event"})
	} else if err == nil {
		if _, err := p.Events(); err != nil {
			out = append(out, Finding{"error", err.Error()})
		}
	}
	if m.AWPVersion != ProtocolVersion {
		out = append(out, Finding{"error", "unsupported awp_version " + m.AWPVersion})
	}
	if m.SchemaVersion != SchemaVersion {
		out = append(out, Finding{"error", "unsupported schema_version " + m.SchemaVersion})
	}
	if c.Session.AllowMultipleActive {
		out = append(out, Finding{"error", "schema version 1 does not allow multiple active sessions"})
	}
	ids := map[string]bool{}
	for _, task := range tasks.Tasks {
		if task.ID == "" || task.Title == "" || task.Objective == "" {
			out = append(out, Finding{"error", "task has missing required fields"})
			continue
		}
		if !validTaskID(task.ID) {
			out = append(out, Finding{"error", "invalid task ID " + task.ID})
		}
		if ids[task.ID] {
			out = append(out, Finding{"error", "duplicate task " + task.ID})
		}
		ids[task.ID] = true
		if !validTaskStatus(task.Status) {
			out = append(out, Finding{"error", "task " + task.ID + " has invalid status " + task.Status})
		}
		if task.Priority != "P0" && task.Priority != "P1" && task.Priority != "P2" && task.Priority != "P3" {
			out = append(out, Finding{"error", "task " + task.ID + " has invalid priority " + task.Priority})
		}
		if _, err := time.Parse(time.RFC3339, task.CreatedAt); err != nil {
			out = append(out, Finding{"error", "task " + task.ID + " has invalid created_at"})
		}
		if _, err := time.Parse(time.RFC3339, task.UpdatedAt); err != nil {
			out = append(out, Finding{"error", "task " + task.ID + " has invalid updated_at"})
		}
	}
	for _, task := range tasks.Tasks {
		for _, dependency := range task.Dependencies {
			if !ids[dependency] {
				out = append(out, Finding{"error", "task " + task.ID + " references missing dependency " + dependency})
			}
		}
	}
	if s.Phase == "" || s.Summary == "" || s.UpdatedAt == "" {
		out = append(out, Finding{"error", "STATUS.yaml has missing required fields"})
	}
	if _, err := time.Parse(time.RFC3339, s.UpdatedAt); err != nil {
		out = append(out, Finding{"error", "STATUS.yaml has invalid updated_at"})
	}
	if s.ActiveTask != nil && !ids[*s.ActiveTask] {
		out = append(out, Finding{"error", "active_task does not exist: " + *s.ActiveTask})
	}
	activeRecords := 0
	sessions := map[string]Session{}
	entries, _ := filepath.Glob(p.Path(".ai/history/sessions/*.yaml"))
	for _, path := range entries {
		var session Session
		rel, _ := filepath.Rel(p.Root, path)
		if err := p.Load(filepath.ToSlash(rel), &session); err != nil {
			out = append(out, Finding{"error", err.Error()})
			continue
		}
		if session.ID == "" || session.Task == "" || session.Provider == "" || session.Role == "" {
			out = append(out, Finding{"error", "session has missing required fields: " + rel})
		}
		if _, err := time.Parse(time.RFC3339, session.StartedAt); err != nil {
			out = append(out, Finding{"error", "session " + session.ID + " has invalid started_at"})
		}
		if session.FinishedAt != nil {
			if _, err := time.Parse(time.RFC3339, *session.FinishedAt); err != nil {
				out = append(out, Finding{"error", "session " + session.ID + " has invalid finished_at"})
			}
		}
		for _, checkpoint := range session.Checkpoints {
			if checkpoint.Summary == "" || checkpoint.Source == "" {
				out = append(out, Finding{"error", "session " + session.ID + " has an incomplete checkpoint"})
			}
			if _, err := time.Parse(time.RFC3339, checkpoint.CreatedAt); err != nil {
				out = append(out, Finding{"error", "session " + session.ID + " has checkpoint with invalid created_at"})
			}
		}
		sessions[session.ID] = session
		if !ids[session.Task] {
			out = append(out, Finding{"error", "session " + session.ID + " references missing task " + session.Task})
		}
		if session.Status != "active" && !validFinishStatus(session.Status) {
			out = append(out, Finding{"error", "session " + session.ID + " has invalid status " + session.Status})
		}
		if session.Status != "active" && (session.FinishedAt == nil || session.Result.Summary == "") {
			out = append(out, Finding{"error", "finalized session is incomplete: " + session.ID})
		}
		if session.Status != "active" && len(session.Result.Validation) == 0 && session.Result.Reason == "" {
			out = append(out, Finding{"error", "finalized session lacks validation or reason: " + session.ID})
		}
		if session.Status == "partial" && len(session.Result.NextActions) == 0 {
			out = append(out, Finding{"error", "partial session lacks next actions: " + session.ID})
		}
		if session.Status == "blocked" && (len(session.Result.Blockers) == 0 || len(session.Result.NextActions) == 0) {
			out = append(out, Finding{"error", "blocked session lacks blockers or next actions: " + session.ID})
		}
		if session.Status == "abandoned" && session.Result.Reason == "" {
			out = append(out, Finding{"error", "abandoned session lacks reason: " + session.ID})
		}
		if session.Status == "active" {
			activeRecords++
		}
	}
	if activeRecords > 1 {
		out = append(out, Finding{"error", "more than one active session exists"})
	}
	if s.ActiveSession == nil && activeRecords != 0 {
		out = append(out, Finding{"error", "active session record exists but STATUS.yaml is clear"})
	}
	if s.ActiveSession != nil {
		var session Session
		if err := p.Load(".ai/history/sessions/"+*s.ActiveSession+".yaml", &session); err != nil {
			out = append(out, Finding{"error", "active_session does not resolve"})
		} else if session.Status != "active" {
			out = append(out, Finding{"error", "active_session does not reference an active record"})
		}
	}
	if s.LatestSession != nil {
		session, ok := sessions[*s.LatestSession]
		if !ok || session.Status == "active" {
			out = append(out, Finding{"error", "latest_session does not reference a finalized session"})
		} else if handoff, err := os.ReadFile(p.Path(".ai/HANDOFF.md")); err != nil || !strings.Contains(string(handoff), session.ID) {
			out = append(out, Finding{"error", "HANDOFF.md is stale or inconsistent"})
		}
	}
	for id, provider := range c.Providers {
		if provider.Enabled {
			if !validProviderID(id) {
				out = append(out, Finding{"error", "invalid provider ID " + id})
			} else if !safeRelativePath(provider.InstructionFile) {
				out = append(out, Finding{"error", "provider " + id + " has an unsafe instruction_file"})
			} else if _, err := os.Stat(p.Path(provider.InstructionFile)); err != nil {
				out = append(out, Finding{"error", "provider file missing: " + provider.InstructionFile})
			}
		}
	}
	for _, rel := range []string{".ai/PROJECT.md", ".ai/RULES.md", ".ai/ARCHITECTURE.md"} {
		b, _ := os.ReadFile(p.Path(rel))
		text := strings.ToLower(string(b))
		if strings.Contains(text, "replace with") || strings.Contains(text, "[project_") {
			level := "warning"
			if strict {
				level = "error"
			}
			out = append(out, Finding{level, rel + " contains template placeholders"})
		}
	}
	for _, rel := range s.References.Files {
		if _, err := os.Stat(p.Path(rel)); err != nil {
			out = append(out, Finding{"warning", "referenced file does not exist: " + rel})
		}
	}
	for _, id := range s.References.Decisions {
		path := id
		if !strings.Contains(path, "/") {
			path = ".ai/decisions/" + id + ".md"
		}
		if _, err := os.Stat(p.Path(path)); err != nil {
			out = append(out, Finding{"error", "referenced decision does not exist: " + id})
		}
	}
	if len(out) == 0 {
		out = append(out, Finding{"ok", "RepoRelay project is valid"})
	}
	return out
}

func validTaskStatus(v string) bool {
	switch v {
	case "created", "planned", "in_progress", "review", "completed", "archived", "blocked":
		return true
	}
	return false
}
func hasError(v []Finding) bool {
	for _, f := range v {
		if f.Level == "error" {
			return true
		}
	}
	return false
}
