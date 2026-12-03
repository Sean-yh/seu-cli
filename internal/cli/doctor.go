package cli

import (
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"slices"
	"time"

	"github.com/spf13/cobra"
)

func addDoctor(root *cobra.Command, commands *registry) {
	commands.add(root, &cobra.Command{
		Use:   "doctor",
		Short: "检查 ego-browser 和数智东南工作台的本机依赖",
		Long: `检查 ego-browser 和数智东南工作台的本机依赖。
ego_browser 的 discoverable 表示找到了可执行文件。
seu_campus 的 workbench_readable 表示读到了当前工作台分类。
退出码 0 表示诊断已完成，包括已确定依赖缺失的情况。退出码 1 表示诊断未完成。`,
		Args: cobra.NoArgs,
	}, "none", "read", func(cmd *cobra.Command, _ []string) (result, error) {
		return doctor(cmd.Context(), browserExecutable, campusExecutable), nil
	})
}

func doctor(ctx context.Context, findBrowser, findCampus func() (string, error)) result {
	browser := "discoverable"
	if _, err := findBrowser(); err != nil {
		browser = "not_found"
	}
	campus, complete := "not_found", true
	if bin, err := findCampus(); err == nil {
		campus, complete = diagnoseCampus(ctx, bin)
	}
	state, code := "ok", 0
	if !complete {
		state, code = "error", 1
	}
	return result{body: object{
		"state":       state,
		"ego_browser": object{"state": browser},
		"seu_campus":  object{"state": campus},
	}, code: code}
}

type campusDoctorReport struct {
	Running              *bool    `json:"running"`
	AccessibilityTrusted *bool    `json:"accessibility_trusted"`
	Session              string   `json:"session"`
	Categories           []string `json:"categories"`
	Error                string   `json:"error"`
}

func (report campusDoctorReport) clientState() string {
	if report.Running == nil || report.AccessibilityTrusted == nil {
		return ""
	}
	running, trusted := *report.Running, *report.AccessibilityTrusted
	switch {
	case report.Session == "not_installed" && !running:
		return "client_not_installed"
	case report.Session == "not_running" && !running:
		return "client_not_running"
	case report.Session == "unknown" && running && !trusted:
		return "accessibility_not_granted"
	case report.Session == "unknown" && running:
		return "session_unconfirmed"
	case report.Session == "signed_in" && running && trusted:
		return "signed_in"
	}
	return ""
}

func diagnoseCampus(ctx context.Context, bin string) (state string, complete bool) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	state, complete = probeCampus(ctx, bin, "status")
	if state == "signed_in" {
		return probeCampus(ctx, bin, "workbench")
	}
	return state, complete
}

func probeCampus(ctx context.Context, bin, action string) (state string, complete bool) {
	cmd := exec.CommandContext(ctx, bin, action)
	cmd.WaitDelay = 2 * time.Second
	output, runErr := cmd.Output()
	switch ctx.Err() {
	case context.DeadlineExceeded:
		return "helper_timeout", false
	case context.Canceled:
		return "interrupted", false
	}
	var exit *exec.ExitError
	if runErr != nil && (!errors.As(runErr, &exit) || exit.ExitCode() != 1) {
		return "helper_failed", false
	}
	var report campusDoctorReport
	if err := json.Unmarshal(output, &report); err != nil {
		return "invalid_helper_output", false
	}
	state = report.clientState()
	// Swift emits an error field when the probe exits with status 1.
	if state == "" || (runErr != nil) != (report.Error != "") {
		return "invalid_helper_output", false
	}
	if action == "status" {
		if runErr != nil && state != "client_not_installed" {
			return "helper_failed", false
		}
		return state, true
	}
	if state != "signed_in" {
		return state, true
	}
	if runErr == nil && len(report.Categories) > 0 && !slices.Contains(report.Categories, "") {
		return "workbench_readable", true
	}
	if runErr != nil && len(report.Categories) == 0 {
		return "workbench_unavailable", true
	}
	return "invalid_helper_output", false
}
