//go:build !darwin

package cli

import "testing"

func TestNonDarwinWorkbenchUnavailable(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	// A helper on PATH cannot make the macOS workbench available on Linux or Windows.
	installStub(t, bin, "seu-campus", stubSpec{
		Kind:    "exit",
		Default: stubRule{ExitCode: 99},
	})
	report := readResult(t, 0, "doctor")
	campus := report["seu_campus"].(map[string]any)
	if report["state"] != "ok" || campus["state"] != "unsupported_platform" {
		t.Fatal(report)
	}
	for _, command := range []string{"list", "services"} {
		report := readResult(t, 1, command, "--live")
		if report["state"] != "catalog_unavailable" || report["reason"] != "unsupported_platform" ||
			report["retryable"] != false || report["fallback"] != "seu-cli services" || report["message"] != errCampusUnsupported.Error() {
			t.Fatal(report)
		}
	}
}
