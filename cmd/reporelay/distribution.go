package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/randy72yt/reporelay/internal/awp"
)

const latestReleaseAPI = "https://api.github.com/repos/randy72yt/reporelay/releases/latest"

func runUpdate(args []string) error {
	fs := flag.NewFlagSet("update", flag.ContinueOnError)
	var check, yes bool
	fs.BoolVar(&check, "check", false, "check without installing")
	fs.BoolVar(&yes, "yes", false, "install the latest release")
	if err := fs.Parse(args); err != nil {
		return err
	}
	latest, err := latestVersion()
	if err != nil {
		return err
	}
	fmt.Printf("Current: %s\nLatest:  %s\n", awp.ProductVersion, latest)
	if latest == awp.ProductVersion {
		fmt.Println("RepoRelay is up to date.")
		return nil
	}
	if check || !yes {
		fmt.Println("Run `reporelay update --yes` to install it.")
		return nil
	}
	if runtime.GOOS == "windows" {
		executable, _ := os.Executable()
		command := "$env:REPORELAY_INSTALL_DIR='" + strings.ReplaceAll(filepath.Dir(executable), "'", "''") + "'; & ([scriptblock]::Create((irm https://raw.githubusercontent.com/randy72yt/reporelay/main/scripts/install.ps1)))"
		cmd := exec.Command("powershell", "-NoProfile", "-Command", command)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		return cmd.Run()
	}
	response, err := httpClient().Get("https://raw.githubusercontent.com/randy72yt/reporelay/main/scripts/install.sh")
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("download installer: HTTP %s", response.Status)
	}
	cmd := exec.Command("sh")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = response.Body, os.Stdout, os.Stderr
	if executable, err := os.Executable(); err == nil {
		cmd.Env = append(os.Environ(), "REPORELAY_INSTALL_DIR="+filepath.Dir(executable))
	}
	return cmd.Run()
}

func latestVersion() (string, error) {
	request, _ := http.NewRequest(http.MethodGet, latestReleaseAPI, nil)
	request.Header.Set("Accept", "application/vnd.github+json")
	response, err := httpClient().Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 1024))
		return "", fmt.Errorf("check latest release: HTTP %s: %s", response.Status, strings.TrimSpace(string(body)))
	}
	var release struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(response.Body).Decode(&release); err != nil {
		return "", err
	}
	version := strings.TrimPrefix(release.TagName, "v")
	if version == "" {
		return "", fmt.Errorf("latest release has no version tag")
	}
	return version, nil
}

func runUninstall(args []string) error {
	fs := flag.NewFlagSet("uninstall", flag.ContinueOnError)
	var yes bool
	fs.BoolVar(&yes, "yes", false, "confirm removal of the current executable")
	if err := fs.Parse(args); err != nil {
		return err
	}
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	executable, err = filepath.EvalSymlinks(executable)
	if err != nil {
		return err
	}
	name := strings.ToLower(filepath.Base(executable))
	if name != "reporelay" && name != "reporelay.exe" {
		return fmt.Errorf("refusing to remove unexpected executable %s", executable)
	}
	if !yes {
		fmt.Printf("Would remove %s\nRun `reporelay uninstall --yes` to confirm.\n", executable)
		return nil
	}
	if runtime.GOOS == "windows" {
		cmd := exec.Command("cmd", "/C", "start", "", "/B", "cmd", "/C", "ping 127.0.0.1 -n 2 >NUL & del /F /Q \""+executable+"\"")
		return cmd.Start()
	}
	if err := os.Remove(executable); err != nil {
		return err
	}
	fmt.Println("Removed", executable)
	fmt.Println("Project .ai state and integrations were preserved.")
	return nil
}

func httpClient() *http.Client { return &http.Client{Timeout: 20 * time.Second} }
