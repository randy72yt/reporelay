package awp

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

type StartOptions struct{ Provider, Role, Task string }
type FinishOptions struct {
	Status, Summary, Reason                 string
	Next, Blockers, Risks, Decisions, Files []string
	Validation                              []Validation
}

func (p *Project) Start(opts StartOptions) (Session, error) {
	_, config, status, tasks, err := p.LoadCore()
	if err != nil {
		return Session{}, err
	}
	if status.ActiveSession != nil {
		return Session{}, fmt.Errorf("session %s is already active", *status.ActiveSession)
	}
	if opts.Provider == "" || opts.Role == "" || opts.Task == "" {
		return Session{}, fmt.Errorf("provider, role, and task are required")
	}
	provider, ok := config.Providers[opts.Provider]
	if !ok {
		return Session{}, fmt.Errorf("provider %s is not configured; run reporelay provider add first", opts.Provider)
	}
	if !provider.Enabled {
		return Session{}, fmt.Errorf("provider %s is disabled", opts.Provider)
	}
	task, err := FindTask(&tasks, opts.Task)
	if err != nil {
		return Session{}, err
	}
	if task.Status == "completed" || task.Status == "archived" {
		return Session{}, fmt.Errorf("task %s cannot be started from status %s", task.ID, task.Status)
	}
	git := ReadGit(p.Root)
	if config.Git.RequireCleanStart && git.Dirty {
		return Session{}, fmt.Errorf("working tree is dirty and require_clean_start is enabled")
	}
	id, err := p.nextSessionID(opts.Provider)
	if err != nil {
		return Session{}, err
	}
	session := Session{ID: id, Provider: opts.Provider, Role: opts.Role, Task: task.ID, Status: "active", StartedAt: Now(), Objective: task.Objective,
		Git:         SessionGit{StartBranch: git.Branch, StartCommit: git.Commit, DirtyAtStart: git.Dirty},
		Result:      SessionResult{FilesChanged: []string{}, Validation: []Validation{}, Decisions: []string{}, Blockers: []string{}, Risks: []string{}, NextActions: []string{}},
		Checkpoints: []Checkpoint{},
	}
	task.Status = "in_progress"
	task.UpdatedAt = Now()
	status.ActiveTask = &task.ID
	status.ActiveSession = &session.ID
	status.UpdatedAt = Now()
	status.Summary = "Session " + session.ID + " is active."
	status.Blockers = []string{}
	status.NextActions = []string{}
	path := ".ai/history/sessions/" + session.ID + ".yaml"
	sessionData, _ := Encode(session)
	taskData, _ := Encode(tasks)
	statusData, _ := Encode(status)
	if err := p.Apply(map[string][]byte{path: sessionData, ".ai/TASKS.yaml": taskData, ".ai/STATUS.yaml": statusData}); err != nil {
		return Session{}, err
	}
	_ = p.AppendEvent(Event{Time: Now(), Type: "session.started", Provider: session.Provider, Task: session.Task, Session: session.ID, Data: map[string]any{"role": session.Role}})
	return session, nil
}

func (p *Project) Finish(opts FinishOptions) (Session, error) {
	_, config, status, tasks, err := p.LoadCore()
	if err != nil {
		return Session{}, err
	}
	if status.ActiveSession == nil {
		return Session{}, fmt.Errorf("no active session")
	}
	if !validFinishStatus(opts.Status) {
		return Session{}, fmt.Errorf("invalid finish status %q", opts.Status)
	}
	if strings.TrimSpace(opts.Summary) == "" {
		return Session{}, fmt.Errorf("summary is required")
	}
	if len(opts.Validation) == 0 && strings.TrimSpace(opts.Reason) == "" {
		return Session{}, fmt.Errorf("validation or --reason is required")
	}
	if opts.Status == "blocked" && len(opts.Blockers) == 0 {
		return Session{}, fmt.Errorf("blocked status requires at least one blocker")
	}
	if opts.Status == "abandoned" && strings.TrimSpace(opts.Reason) == "" {
		return Session{}, fmt.Errorf("abandoned status requires a reason")
	}
	if (opts.Status == "partial" || opts.Status == "blocked") && len(opts.Next) == 0 {
		return Session{}, fmt.Errorf("%s status requires at least one next action", opts.Status)
	}
	path := ".ai/history/sessions/" + *status.ActiveSession + ".yaml"
	var session Session
	if err := p.Load(path, &session); err != nil {
		return Session{}, err
	}
	if session.Status != "active" {
		return Session{}, fmt.Errorf("session %s is not active", session.ID)
	}
	git := ReadGit(p.Root)
	if config.Git.RequireCommitOnFinish && git.Dirty {
		return Session{}, fmt.Errorf("working tree is dirty and require_commit_on_finish is enabled")
	}
	now := Now()
	session.Status = opts.Status
	session.FinishedAt = &now
	session.Git.EndBranch = &git.Branch
	session.Git.EndCommit = &git.Commit
	session.Git.DirtyAtFinish = &git.Dirty
	files := opts.Files
	if len(files) == 0 {
		files = git.Files
	}
	session.Result = SessionResult{Summary: opts.Summary, FilesChanged: nonNil(files), Validation: nonNilValidation(opts.Validation), Decisions: nonNil(opts.Decisions), Blockers: nonNil(opts.Blockers), Risks: nonNil(opts.Risks), NextActions: nonNil(opts.Next), Reason: opts.Reason}
	task, err := FindTask(&tasks, session.Task)
	if err != nil {
		return Session{}, err
	}
	switch opts.Status {
	case "completed":
		task.Status = "review"
	case "blocked":
		task.Status = "blocked"
	default:
		task.Status = "in_progress"
	}
	task.UpdatedAt = now
	status.ActiveSession = nil
	status.LatestSession = &session.ID
	status.ActiveTask = &task.ID
	status.UpdatedAt = now
	status.Summary = opts.Summary
	status.Blockers = nonNil(opts.Blockers)
	status.NextActions = nonNil(opts.Next)
	status.References.Decisions = nonNil(opts.Decisions)
	status.References.Files = nonNil(files)
	handoff := renderHandoff(session)
	sessionData, _ := Encode(session)
	taskData, _ := Encode(tasks)
	statusData, _ := Encode(status)
	if err := p.Apply(map[string][]byte{path: sessionData, ".ai/TASKS.yaml": taskData, ".ai/STATUS.yaml": statusData, ".ai/HANDOFF.md": []byte(handoff)}); err != nil {
		return Session{}, err
	}
	_ = p.AppendEvent(Event{Time: now, Type: "session.finished", Provider: session.Provider, Task: session.Task, Session: session.ID, Data: map[string]any{"status": session.Status, "summary": session.Result.Summary}})
	return session, nil
}

func (p *Project) nextSessionID(provider string) (string, error) {
	prefix := "session-" + time.Now().UTC().Format("20060102") + "-" + sanitize(provider) + "-"
	for index := 1; index < 10000; index++ {
		id := fmt.Sprintf("%s%03d", prefix, index)
		if _, err := os.Stat(p.Path(".ai/history/sessions/" + id + ".yaml")); os.IsNotExist(err) {
			return id, nil
		}
	}
	return "", fmt.Errorf("session ID space exhausted for %s", prefix)
}

func sanitize(v string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(v) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "provider"
	}
	return b.String()
}
func validFinishStatus(v string) bool {
	switch v {
	case "completed", "partial", "blocked", "abandoned":
		return true
	}
	return false
}
func nonNil(v []string) []string {
	if v == nil {
		return []string{}
	}
	sort.Strings(v)
	return v
}
func nonNilValidation(v []Validation) []Validation {
	if v == nil {
		return []Validation{}
	}
	return v
}
func renderHandoff(s Session) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Latest Handoff\n\nGenerated by RepoRelay from `%s.yaml`.\n\n", s.ID)
	fmt.Fprintf(&b, "- Provider: %s\n- Role: %s\n- Task: %s\n- Status: %s\n- Finished: %s\n\n", s.Provider, s.Role, s.Task, s.Status, valuePtr(s.FinishedAt))
	fmt.Fprintf(&b, "## Summary\n\n%s\n", s.Result.Summary)
	writeList(&b, "Files Changed", s.Result.FilesChanged)
	writeValidation(&b, s.Result.Validation)
	writeList(&b, "Decisions", s.Result.Decisions)
	writeList(&b, "Blockers", s.Result.Blockers)
	writeList(&b, "Risks", s.Result.Risks)
	writeList(&b, "Next Actions", s.Result.NextActions)
	return b.String()
}

func writeList(b *strings.Builder, title string, values []string) {
	fmt.Fprintf(b, "\n## %s\n\n", title)
	if len(values) == 0 {
		fmt.Fprintln(b, "- None")
		return
	}
	for _, v := range values {
		fmt.Fprintln(b, "- "+v)
	}
}
func writeValidation(b *strings.Builder, values []Validation) {
	fmt.Fprintln(b, "\n## Validation")
	if len(values) == 0 {
		fmt.Fprintln(b, "\n- Not run")
		return
	}
	for _, v := range values {
		fmt.Fprintf(b, "\n- `%s`: %s\n", v.Command, v.Result)
	}
}
func valuePtr(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}
