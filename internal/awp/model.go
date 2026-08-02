package awp

import "time"

const (
	ProtocolVersion = "0.2"
	SchemaVersion   = "1"
	ProductVersion  = "0.3.0"
)

type Manifest struct {
	AWPVersion    string            `json:"awp_version"`
	SchemaVersion string            `json:"schema_version"`
	Paths         map[string]string `json:"paths"`
}

type Provider struct {
	Enabled         bool   `json:"enabled"`
	InstructionFile string `json:"instruction_file"`
}

type Config struct {
	Providers map[string]Provider `json:"providers"`
	Session   SessionPolicy       `json:"session"`
	Git       GitPolicy           `json:"git"`
}

type SessionPolicy struct {
	AllowMultipleActive bool `json:"allow_multiple_active"`
}

type GitPolicy struct {
	WarnOnDirtyStart      bool `json:"warn_on_dirty_start"`
	RequireCleanStart     bool `json:"require_clean_start"`
	RequireCommitOnFinish bool `json:"require_commit_on_finish"`
}

type Status struct {
	UpdatedAt     string     `json:"updated_at"`
	Phase         string     `json:"phase"`
	ActiveTask    *string    `json:"active_task"`
	ActiveSession *string    `json:"active_session"`
	LatestSession *string    `json:"latest_session"`
	Summary       string     `json:"summary"`
	Blockers      []string   `json:"blockers"`
	NextActions   []string   `json:"next_actions"`
	References    References `json:"references"`
}

type References struct {
	Decisions []string `json:"decisions"`
	Files     []string `json:"files"`
}

type TaskList struct {
	Tasks []Task `json:"tasks"`
}

type Task struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	Status       string   `json:"status"`
	Priority     string   `json:"priority"`
	Role         string   `json:"role"`
	Owner        *string  `json:"owner"`
	Objective    string   `json:"objective"`
	Acceptance   []string `json:"acceptance"`
	Dependencies []string `json:"dependencies"`
	ExternalRef  *string  `json:"external_ref"`
	CreatedAt    string   `json:"created_at"`
	UpdatedAt    string   `json:"updated_at"`
}

type Session struct {
	ID          string        `json:"id"`
	Provider    string        `json:"provider"`
	Role        string        `json:"role"`
	Task        string        `json:"task"`
	Status      string        `json:"status"`
	StartedAt   string        `json:"started_at"`
	FinishedAt  *string       `json:"finished_at"`
	Objective   string        `json:"objective"`
	Git         SessionGit    `json:"git"`
	Result      SessionResult `json:"result"`
	Checkpoints []Checkpoint  `json:"checkpoints"`
}

type Checkpoint struct {
	CreatedAt   string   `json:"created_at"`
	Summary     string   `json:"summary"`
	NextActions []string `json:"next_actions"`
	Files       []string `json:"files"`
	Source      string   `json:"source"`
}

type Event struct {
	Time     string         `json:"time"`
	Type     string         `json:"type"`
	Provider string         `json:"provider,omitempty"`
	Task     string         `json:"task,omitempty"`
	Session  string         `json:"session,omitempty"`
	Data     map[string]any `json:"data,omitempty"`
}

type SessionGit struct {
	StartBranch   string  `json:"start_branch"`
	StartCommit   string  `json:"start_commit"`
	EndBranch     *string `json:"end_branch"`
	EndCommit     *string `json:"end_commit"`
	DirtyAtStart  bool    `json:"dirty_at_start"`
	DirtyAtFinish *bool   `json:"dirty_at_finish"`
}

type Validation struct {
	Command string `json:"command"`
	Result  string `json:"result"`
}

type SessionResult struct {
	Summary      string       `json:"summary"`
	FilesChanged []string     `json:"files_changed"`
	Validation   []Validation `json:"validation"`
	Decisions    []string     `json:"decisions"`
	Blockers     []string     `json:"blockers"`
	Risks        []string     `json:"risks"`
	NextActions  []string     `json:"next_actions"`
	Reason       string       `json:"reason,omitempty"`
}

func Now() string { return time.Now().UTC().Format(time.RFC3339) }

func DefaultManifest() Manifest {
	return Manifest{AWPVersion: ProtocolVersion, SchemaVersion: SchemaVersion, Paths: map[string]string{
		"config": ".ai/config.yaml", "project": ".ai/PROJECT.md", "rules": ".ai/RULES.md",
		"architecture": ".ai/ARCHITECTURE.md", "status": ".ai/STATUS.yaml", "tasks": ".ai/TASKS.yaml",
		"handoff": ".ai/HANDOFF.md", "decisions": ".ai/decisions", "sessions": ".ai/history/sessions", "events": ".ai/history/events.jsonl",
	}}
}

func DefaultConfig() Config {
	return Config{Providers: map[string]Provider{}, Session: SessionPolicy{}, Git: GitPolicy{WarnOnDirtyStart: true}}
}

func DefaultStatus() Status {
	return Status{UpdatedAt: Now(), Phase: "planning", Summary: "RepoRelay initialized; define the first task.", Blockers: []string{}, NextActions: []string{"Add a task to .ai/TASKS.yaml."}, References: References{Decisions: []string{}, Files: []string{}}}
}
