package cli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"
)

func TestDoctorSchema(t *testing.T) {
	schema := readResult(t, 0, "schema", "doctor")
	if schema["state"] != "ok" || schema["authentication"] != "none" || schema["effect"] != "read" ||
		!reflect.DeepEqual(schema["command"], []any{"doctor"}) {
		t.Fatal(schema)
	}
}

func TestDoctor(t *testing.T) {
	const signedIn = `{"running":true,"accessibility_trusted":true,"session":"signed_in","account":"synthetic-user"}`
	const visible = `{"running":true,"accessibility_trusted":true,"session":"signed_in","categories":["全部应用"]}`
	const notRunning = `{"running":false,"accessibility_trusted":true,"session":"not_running"}`
	const helper = `#!/bin/sh
[ "$#" -eq 1 ] || exit 2
printf '%s\n' '/synthetic/private/path' >&2
case "$1" in
  status)
    printf '%s\n' "$DOCTOR_TEST_STATUS"
    exit "$DOCTOR_TEST_STATUS_EXIT"
    ;;
  workbench)
    [ -n "$DOCTOR_TEST_WORKBENCH" ] || exit 2
    printf '%s\n' "$DOCTOR_TEST_WORKBENCH"
    exit "$DOCTOR_TEST_WORKBENCH_EXIT"
    ;;
esac
exit 2
`
	for _, tc := range []struct {
		name                      string
		noBrowser                 bool
		status, workbench         string
		statusExit, workbenchExit int
		wantCampus                string
		wantCode                  int
	}{
		{name: "ready", status: signedIn, workbench: visible, wantCampus: "workbench_readable"},
		{name: "no browser", noBrowser: true, status: signedIn, workbench: visible, wantCampus: "workbench_readable"},
		{name: "no helper", wantCampus: "not_found"},
		{name: "both missing", noBrowser: true, wantCampus: "not_found"},
		{
			name:       "client not installed",
			status:     `{"running":false,"accessibility_trusted":false,"session":"not_installed","error":"/synthetic/private/path"}`,
			statusExit: 1,
			wantCampus: "client_not_installed",
		},
		{name: "client not running", status: notRunning, wantCampus: "client_not_running"},
		{
			name:       "no accessibility permission",
			status:     `{"running":true,"accessibility_trusted":false,"session":"unknown"}`,
			wantCampus: "accessibility_not_granted",
		},
		{
			name:       "session unconfirmed",
			status:     `{"running":true,"accessibility_trusted":true,"session":"unknown"}`,
			wantCampus: "session_unconfirmed",
		},
		{
			name:          "workbench unavailable",
			status:        signedIn,
			workbench:     `{"running":true,"accessibility_trusted":true,"session":"signed_in","error":"/synthetic/private/path"}`,
			workbenchExit: 1,
			wantCampus:    "workbench_unavailable",
		},
		{
			name:          "client exits before workbench probe",
			status:        signedIn,
			workbench:     `{"running":false,"accessibility_trusted":true,"session":"not_running","error":"synthetic-error"}`,
			workbenchExit: 1,
			wantCampus:    "client_not_running",
		},
		{name: "invalid JSON", status: "/synthetic/private/path", wantCampus: "invalid_helper_output", wantCode: 1},
		{name: "incomplete status", status: `{"session":"signed_in"}`, wantCampus: "invalid_helper_output", wantCode: 1},
		{
			name:       "invalid workbench categories",
			status:     signedIn,
			workbench:  `{"running":true,"accessibility_trusted":true,"session":"signed_in","categories":[null]}`,
			wantCampus: "invalid_helper_output",
			wantCode:   1,
		},
		{name: "workbench fails without a reason", status: signedIn, workbench: signedIn, workbenchExit: 1, wantCampus: "invalid_helper_output", wantCode: 1},
		{name: "helper fails", status: signedIn, statusExit: 3, wantCampus: "helper_failed", wantCode: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bin := t.TempDir()
			t.Setenv("PATH", bin)
			browserMarker := filepath.Join(bin, "browser-invoked")
			t.Setenv("DOCTOR_TEST_BROWSER_MARKER", browserMarker)
			wantBrowser := "not_found"
			if !tc.noBrowser {
				driver := `#!/bin/sh
printf 'invoked\n' > "$DOCTOR_TEST_BROWSER_MARKER"
`
				if err := os.WriteFile(filepath.Join(bin, "ego-browser"), []byte(driver), 0700); err != nil {
					t.Fatal(err)
				}
				wantBrowser = "discoverable"
			}
			if tc.status != "" {
				t.Setenv("DOCTOR_TEST_STATUS", tc.status)
				t.Setenv("DOCTOR_TEST_STATUS_EXIT", strconv.Itoa(tc.statusExit))
				t.Setenv("DOCTOR_TEST_WORKBENCH", tc.workbench)
				t.Setenv("DOCTOR_TEST_WORKBENCH_EXIT", strconv.Itoa(tc.workbenchExit))
				if err := os.WriteFile(filepath.Join(bin, "seu-campus"), []byte(helper), 0700); err != nil {
					t.Fatal(err)
				}
			}
			report := doctor(context.Background(),
				func() (string, error) { return exec.LookPath("ego-browser") },
				func() (string, error) { return exec.LookPath("seu-campus") },
				nil,
			)
			wantState := "ok"
			if tc.wantCode != 0 {
				wantState = "error"
			}
			want := object{
				"state":       wantState,
				"ego_browser": object{"state": wantBrowser},
				"seu_campus":  object{"state": tc.wantCampus},
			}
			if report.code != tc.wantCode || !reflect.DeepEqual(report.body, want) {
				t.Fatalf("got exit %d and %#v, want exit %d and %#v", report.code, report.body, tc.wantCode, want)
			}
			if _, err := os.Stat(browserMarker); !os.IsNotExist(err) {
				t.Fatalf("expected no browser invocation, stat error %v", err)
			}
		})
	}
}
