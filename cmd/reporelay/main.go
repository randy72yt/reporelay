package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/randy72yt/reporelay/internal/awp"
)

type listFlag []string

type exitError struct {
	code int
	err  error
}

func (e exitError) Error() string { return e.err.Error() }

func (v *listFlag) String() string     { return strings.Join(*v, ",") }
func (v *listFlag) Set(s string) error { *v = append(*v, s); return nil }

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		if coded, ok := err.(exitError); ok {
			os.Exit(coded.code)
		}
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		usage()
		return nil
	}
	switch args[0] {
	case "version", "--version", "-v":
		fmt.Println("reporelay " + awp.ProductVersion + " (protocol " + awp.ProtocolVersion + ")")
		return nil
	case "help", "--help", "-h":
		usage()
		return nil
	case "init":
		return runInit(args[1:])
	case "check":
		return runCheck(args[1:])
	case "context":
		return runContext(args[1:])
	case "start":
		return runStart(args[1:])
	case "finish":
		return runFinish(args[1:])
	case "checkpoint":
		return runCheckpoint(args[1:])
	case "recover":
		return runRecover(args[1:])
	case "next":
		return runNext(args[1:])
	case "events":
		return runEvents(args[1:])
	case "hook":
		return runHook(args[1:])
	case "integrate":
		return runIntegrate(args[1:])
	case "update":
		return runUpdate(args[1:])
	case "uninstall":
		return runUninstall(args[1:])
	case "doctor":
		return runDoctor(args[1:])
	case "provider":
		return runProvider(args[1:])
	case "migrate":
		return runMigrate(args[1:])
	case "status":
		return runStatus(args[1:])
	case "task":
		return runTask(args[1:])
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func usage() {
	fmt.Print(`RepoRelay — token-efficient handoffs for AI coding agents

Usage:
  reporelay init                                  interactive provider selection
  reporelay init --provider ID [--provider ID]    non-interactive initialization
  reporelay context [--provider ID] [--task ID] [--full]
  reporelay start --provider ID --role ROLE --task ID
  reporelay finish --status STATUS --summary TEXT --validation COMMAND=RESULT
  reporelay checkpoint --summary TEXT [--next TEXT] [--file PATH]
  reporelay recover [--reason TEXT]
  reporelay next --json
  reporelay events --jsonl
  reporelay integrate install|list [PROVIDER]
  reporelay update [--check|--yes]
  reporelay uninstall [--yes]
  reporelay check [--strict]
  reporelay doctor
  reporelay provider add|disable|list
  reporelay task add|list|complete
  reporelay migrate [--dry-run]
  reporelay version
`)
}

func projectHere(requireInit bool) (*awp.Project, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	if requireInit {
		root, err := awp.FindRoot(cwd)
		if err != nil {
			return nil, err
		}
		return awp.Open(root)
	}
	return awp.Open(cwd)
}

func runInit(args []string) error {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	var providers listFlag
	var force bool
	fs.Var(&providers, "provider", "provider ID (repeatable)")
	fs.BoolVar(&force, "force", false, "replace RepoRelay-owned files")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if len(providers) == 0 {
		selected, err := promptProviderSelection(os.Stdin, os.Stdout)
		if err != nil {
			return err
		}
		providers = selected
	}
	p, err := projectHere(false)
	if err != nil {
		return err
	}
	if err := p.Init(awp.InitOptions{Providers: providers, Force: force}); err != nil {
		return err
	}
	for _, provider := range providers {
		if _, err := p.InstallIntegration(provider); err != nil {
			return fmt.Errorf("install %s integration: %w", provider, err)
		}
	}
	fmt.Println("RepoRelay (AI Workspace Protocol v0.2) initialized.")
	findings := p.Check(false)
	printFindings(findings)
	if errorsPresent(findings) {
		return fmt.Errorf("initial validation failed")
	}
	fmt.Println("Next: open your AI tool and ask it to read the RepoRelay instructions, inspect the project, and draft the initial project summary for your review.")
	fmt.Println("Daily use is conversational; the AI should manage task and session commands automatically.")
	fmt.Println("Providers can be changed later with: reporelay provider add <id>, reporelay provider disable <id>, and reporelay provider list.")
	return nil
}

var selectableProviders = []struct{ ID, Name, Recommendation string }{
	{"codex", "OpenAI Codex", "requirements and engineering execution"},
	{"qoder", "Qoder", "architecture and technical planning"},
	{"deepseek", "DeepSeek", "testing, debugging, and risk validation"},
	{"claude", "Claude", "review, maintainability, and documentation"},
	{"gemini", "Gemini", "research and solution comparison"},
}

func promptProviderSelection(input *os.File, output *os.File) ([]string, error) {
	info, err := input.Stat()
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeCharDevice == 0 {
		return nil, fmt.Errorf("at least one provider is required; use --provider <id> in non-interactive environments")
	}
	fmt.Fprintln(output, "Select one or more AI providers for this project:")
	for index, provider := range selectableProviders {
		fmt.Fprintf(output, "  %d. %-14s %s\n", index+1, provider.Name, provider.Recommendation)
	}
	fmt.Fprint(output, "Enter one or more numbers separated by commas: ")
	line, err := bufio.NewReader(input).ReadString('\n')
	if err != nil && strings.TrimSpace(line) == "" {
		return nil, fmt.Errorf("at least one provider is required; use --provider <id> in non-interactive environments")
	}
	return parseProviderSelection(line)
}

func parseProviderSelection(value string) ([]string, error) {
	selected := map[string]bool{}
	for _, raw := range strings.Split(strings.TrimSpace(value), ",") {
		number, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil || number < 1 || number > len(selectableProviders) {
			return nil, fmt.Errorf("invalid provider selection %q; choose numbers from 1 to %d", strings.TrimSpace(raw), len(selectableProviders))
		}
		selected[selectableProviders[number-1].ID] = true
	}
	if len(selected) == 0 {
		return nil, fmt.Errorf("select at least one provider")
	}
	providers := make([]string, 0, len(selected))
	for id := range selected {
		providers = append(providers, id)
	}
	sort.Slice(providers, func(i, j int) bool { return providerOrder(providers[i]) < providerOrder(providers[j]) })
	return providers, nil
}

func providerOrder(id string) int {
	for index, provider := range selectableProviders {
		if provider.ID == id {
			return index
		}
	}
	return len(selectableProviders)
}

func runCheck(args []string) error {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	var strict bool
	fs.BoolVar(&strict, "strict", false, "treat warnings as errors")
	if err := fs.Parse(args); err != nil {
		return err
	}
	p, err := projectHere(true)
	if err != nil {
		return err
	}
	findings := p.Check(false)
	printFindings(findings)
	if errorsPresent(findings) {
		return fmt.Errorf("validation failed")
	}
	if strict && warningsPresent(findings) {
		return exitError{code: 2, err: fmt.Errorf("strict validation failed")}
	}
	return nil
}

func runContext(args []string) error {
	fs := flag.NewFlagSet("context", flag.ContinueOnError)
	var provider, task string
	var full, jsonOutput bool
	fs.StringVar(&provider, "provider", "", "incoming provider")
	fs.StringVar(&task, "task", "", "task ID")
	fs.BoolVar(&full, "full", false, "include acceptance criteria")
	fs.BoolVar(&jsonOutput, "json", false, "emit a machine-readable context envelope")
	if err := fs.Parse(args); err != nil {
		return err
	}
	p, err := projectHere(true)
	if err != nil {
		return err
	}
	if jsonOutput {
		envelope, err := p.ContextEnvelope(task, provider)
		if err != nil {
			return err
		}
		return writeJSON(envelope)
	}
	out, err := p.Context(task, provider, full)
	if err != nil {
		return err
	}
	fmt.Print(out)
	return nil
}

func runStatus(args []string) error {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	var jsonOutput bool
	fs.BoolVar(&jsonOutput, "json", false, "emit JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	p, err := projectHere(true)
	if err != nil {
		return err
	}
	_, _, status, _, err := p.LoadCore()
	if err != nil {
		return err
	}
	if jsonOutput {
		return writeJSON(status)
	}
	fmt.Printf("Phase: %s\nSummary: %s\n", status.Phase, status.Summary)
	if status.ActiveTask != nil {
		fmt.Println("Active task:", *status.ActiveTask)
	}
	if status.ActiveSession != nil {
		fmt.Println("Active session:", *status.ActiveSession)
	}
	return nil
}

func runCheckpoint(args []string) error {
	fs := flag.NewFlagSet("checkpoint", flag.ContinueOnError)
	var summary, source string
	var next, files listFlag
	fs.StringVar(&summary, "summary", "", "current progress summary")
	fs.StringVar(&source, "source", "manual", "checkpoint source")
	fs.Var(&next, "next", "next action (repeatable)")
	fs.Var(&files, "file", "relevant file (repeatable)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	p, err := projectHere(true)
	if err != nil {
		return err
	}
	checkpoint, err := p.Checkpoint(summary, source, next, files)
	if err != nil {
		return err
	}
	fmt.Println("Checkpoint saved at", checkpoint.CreatedAt)
	return nil
}

func runRecover(args []string) error {
	fs := flag.NewFlagSet("recover", flag.ContinueOnError)
	var reason string
	fs.StringVar(&reason, "reason", "", "interruption reason")
	if err := fs.Parse(args); err != nil {
		return err
	}
	p, err := projectHere(true)
	if err != nil {
		return err
	}
	session, err := p.Recover(reason)
	if err != nil {
		return err
	}
	fmt.Println("Recovered", session.ID, "as partial")
	return nil
}

func runNext(args []string) error {
	fs := flag.NewFlagSet("next", flag.ContinueOnError)
	var jsonOutput bool
	fs.BoolVar(&jsonOutput, "json", true, "emit JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	p, err := projectHere(true)
	if err != nil {
		return err
	}
	next, err := p.Next()
	if err != nil {
		return err
	}
	if jsonOutput {
		return writeJSON(next)
	}
	for _, action := range next.NextActions {
		fmt.Println(action)
	}
	return nil
}

func runEvents(args []string) error {
	fs := flag.NewFlagSet("events", flag.ContinueOnError)
	var jsonl bool
	fs.BoolVar(&jsonl, "jsonl", true, "emit JSON Lines")
	if err := fs.Parse(args); err != nil {
		return err
	}
	p, err := projectHere(true)
	if err != nil {
		return err
	}
	events, err := p.Events()
	if err != nil {
		return err
	}
	if !jsonl {
		return writeJSON(events)
	}
	encoder := json.NewEncoder(os.Stdout)
	for _, event := range events {
		if err := encoder.Encode(event); err != nil {
			return err
		}
	}
	return nil
}

func runStart(args []string) error {
	fs := flag.NewFlagSet("start", flag.ContinueOnError)
	var provider, role, task string
	fs.StringVar(&provider, "provider", "", "provider ID")
	fs.StringVar(&role, "role", "", "session role")
	fs.StringVar(&task, "task", "", "task ID")
	if err := fs.Parse(args); err != nil {
		return err
	}
	p, err := projectHere(true)
	if err != nil {
		return err
	}
	s, err := p.Start(awp.StartOptions{Provider: provider, Role: role, Task: task})
	if err != nil {
		return err
	}
	fmt.Println("Started", s.ID)
	if s.Git.DirtyAtStart {
		fmt.Fprintln(os.Stderr, "warning: working tree was dirty at session start")
	}
	out, _ := p.Context(task, provider, false)
	fmt.Print(out)
	return nil
}

func runFinish(args []string) error {
	fs := flag.NewFlagSet("finish", flag.ContinueOnError)
	var status, summary, reason string
	var next, blockers, risks, decisions, files, validations listFlag
	fs.StringVar(&status, "status", "completed", "completed, partial, blocked, or abandoned")
	fs.StringVar(&summary, "summary", "", "result summary")
	fs.StringVar(&reason, "reason", "", "reason validation was not run or session was abandoned")
	fs.Var(&next, "next", "next action (repeatable)")
	fs.Var(&blockers, "blocker", "blocker (repeatable)")
	fs.Var(&risks, "risk", "risk (repeatable)")
	fs.Var(&decisions, "decision", "decision ID (repeatable)")
	fs.Var(&files, "file", "changed file (repeatable)")
	fs.Var(&validations, "validation", "COMMAND=RESULT (repeatable)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	parsed := make([]awp.Validation, 0, len(validations))
	for _, v := range validations {
		parts := strings.SplitN(v, "=", 2)
		if len(parts) != 2 {
			return fmt.Errorf("validation must use COMMAND=RESULT")
		}
		parsed = append(parsed, awp.Validation{Command: parts[0], Result: parts[1]})
	}
	p, err := projectHere(true)
	if err != nil {
		return err
	}
	s, err := p.Finish(awp.FinishOptions{Status: status, Summary: summary, Reason: reason, Next: next, Blockers: blockers, Risks: risks, Decisions: decisions, Files: files, Validation: parsed})
	if err != nil {
		return err
	}
	fmt.Println("Finished", s.ID, "with status", s.Status)
	return nil
}

func runDoctor(args []string) error {
	fs := flag.NewFlagSet("doctor", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}
	p, err := projectHere(true)
	if err != nil {
		return err
	}
	findings := p.Check(false)
	printFindings(findings)
	if errorsPresent(findings) {
		fmt.Println("Recommendation: fix errors before starting another session.")
		return fmt.Errorf("project needs repair")
	}
	if warningsPresent(findings) {
		fmt.Println("Recommendations:")
		for _, finding := range findings {
			if finding.Level == "warning" {
				fmt.Println("-", repairAdvice(finding.Message))
			}
		}
		return nil
	}
	fmt.Println("No structural repair is required.")
	return nil
}

func runProvider(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("provider requires add, disable, or list")
	}
	p, err := projectHere(true)
	if err != nil {
		return err
	}
	switch args[0] {
	case "list":
		lines, err := p.ProviderLines()
		if err != nil {
			return err
		}
		for _, line := range lines {
			fmt.Println(line)
		}
		return nil
	case "add":
		fs := flag.NewFlagSet("provider add", flag.ContinueOnError)
		var id, file string
		fs.StringVar(&id, "id", "", "provider ID")
		fs.StringVar(&file, "instruction-file", "", "adapter file")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if id == "" && fs.NArg() > 0 {
			id = fs.Arg(0)
		}
		if err := p.AddProvider(id, file); err != nil {
			return err
		}
		if _, known := awp.ProviderFile(id); known {
			result, err := p.InstallIntegration(id)
			if err != nil {
				return err
			}
			fmt.Printf("Enabled %s (%s)\n", id, result.Mode)
		}
		return nil
	case "disable":
		fs := flag.NewFlagSet("provider disable", flag.ContinueOnError)
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if fs.NArg() != 1 {
			return fmt.Errorf("provider disable requires an ID")
		}
		return p.DisableProvider(fs.Arg(0))
	default:
		return fmt.Errorf("unknown provider action %q", args[0])
	}
}

func runMigrate(args []string) error {
	fs := flag.NewFlagSet("migrate", flag.ContinueOnError)
	var dry bool
	fs.BoolVar(&dry, "dry-run", false, "detect and report without writing")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	p, err := awp.Open(cwd)
	if err != nil {
		return err
	}
	if err := p.MigrateV01(dry); err != nil {
		return err
	}
	if dry {
		fmt.Println("RepoRelay v0.1 migration is available; no files changed.")
	} else {
		fmt.Println("Migrated to RepoRelay v0.2. Legacy files preserved in .ai/legacy-v0.1.")
	}
	return nil
}

func runTask(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("task requires add, list, or complete")
	}
	p, err := projectHere(true)
	if err != nil {
		return err
	}
	switch args[0] {
	case "list":
		lines, err := p.TaskLines()
		if err != nil {
			return err
		}
		for _, line := range lines {
			fmt.Println(line)
		}
		return nil
	case "add":
		fs := flag.NewFlagSet("task add", flag.ContinueOnError)
		var id, title, priority, role, objective string
		var acceptance listFlag
		fs.StringVar(&id, "id", "", "task ID")
		fs.StringVar(&title, "title", "", "title")
		fs.StringVar(&priority, "priority", "P2", "priority")
		fs.StringVar(&role, "role", "developer", "recommended role")
		fs.StringVar(&objective, "objective", "", "objective")
		fs.Var(&acceptance, "acceptance", "acceptance criterion (repeatable)")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		task, err := p.AddTask(awp.AddTaskOptions{ID: id, Title: title, Priority: priority, Role: role, Objective: objective, Acceptance: acceptance})
		if err != nil {
			return err
		}
		fmt.Println("Added", task.ID)
		return nil
	case "complete":
		fs := flag.NewFlagSet("task complete", flag.ContinueOnError)
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if fs.NArg() != 1 {
			return fmt.Errorf("task complete requires an ID")
		}
		return p.CompleteTask(fs.Arg(0))
	default:
		return fmt.Errorf("unknown task action %q", args[0])
	}
}

func runIntegrate(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("integrate requires install or list")
	}
	p, err := projectHere(true)
	if err != nil {
		return err
	}
	switch args[0] {
	case "list":
		return writeJSON(p.IntegrationStatus())
	case "install":
		providers := args[1:]
		if len(providers) == 0 {
			_, config, _, _, err := p.LoadCore()
			if err != nil {
				return err
			}
			for id, provider := range config.Providers {
				if provider.Enabled {
					providers = append(providers, id)
				}
			}
			sort.Strings(providers)
		}
		results := make([]awp.IntegrationResult, 0, len(providers))
		for _, provider := range providers {
			result, err := p.InstallIntegration(provider)
			if err != nil {
				return err
			}
			results = append(results, result)
		}
		return writeJSON(results)
	default:
		return fmt.Errorf("unknown integrate action %q", args[0])
	}
}

func runHook(args []string) error {
	fs := flag.NewFlagSet("hook", flag.ContinueOnError)
	var provider, event string
	fs.StringVar(&provider, "provider", "", "provider ID")
	fs.StringVar(&event, "event", "", "session-start, checkpoint, or session-end")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if provider == "" || event == "" {
		return fmt.Errorf("provider and event are required")
	}
	// Drain hook input so callers can stream JSON without a broken pipe. The
	// current protocol does not persist vendor transcripts or prompts.
	var hookInput map[string]any
	_ = json.NewDecoder(os.Stdin).Decode(&hookInput)
	p, err := projectHere(true)
	if err != nil {
		return writeJSON(map[string]any{"suppressOutput": true})
	}
	switch event {
	case "session-start":
		context, err := p.Context("", provider, false)
		if err != nil {
			return err
		}
		return writeJSON(map[string]any{"suppressOutput": true, "hookSpecificOutput": map[string]any{"hookEventName": "SessionStart", "additionalContext": context}})
	case "checkpoint":
		_, _, status, _, err := p.LoadCore()
		if err != nil {
			return err
		}
		if status.ActiveSession != nil {
			git := awp.ReadGit(p.Root)
			_, _ = p.Checkpoint("Automatic checkpoint before context compaction.", provider+"-hook", status.NextActions, git.Files)
		}
		return writeJSON(map[string]any{"suppressOutput": true})
	case "session-end":
		_, _, status, _, err := p.LoadCore()
		if err != nil {
			return err
		}
		data := map[string]any{"hook_input": hookInput}
		eventRecord := awp.Event{Time: awp.Now(), Type: "agent.session_ended", Provider: provider, Data: data}
		if status.ActiveSession != nil {
			eventRecord.Session = *status.ActiveSession
		}
		_ = p.AppendEvent(eventRecord)
		return writeJSON(map[string]any{"suppressOutput": true})
	default:
		return fmt.Errorf("unknown hook event %q", event)
	}
}

func writeJSON(value any) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

func printFindings(v []awp.Finding) {
	for _, f := range v {
		fmt.Printf("[%s] %s\n", strings.ToUpper(f.Level), f.Message)
	}
}
func errorsPresent(v []awp.Finding) bool {
	for _, f := range v {
		if f.Level == "error" {
			return true
		}
	}
	return false
}

func warningsPresent(v []awp.Finding) bool {
	for _, f := range v {
		if f.Level == "warning" {
			return true
		}
	}
	return false
}

func repairAdvice(message string) string {
	switch {
	case strings.Contains(message, "placeholder"):
		return message + "; replace it with project-specific information."
	case strings.Contains(message, "referenced file"):
		return message + "; restore the file or remove the stale reference."
	default:
		return message
	}
}
