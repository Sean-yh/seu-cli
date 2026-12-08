package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLinuxWorkbenchUnavailable(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	// A helper on PATH cannot make the macOS workbench available on Linux.
	if err := os.WriteFile(filepath.Join(bin, "seu-campus"), []byte("#!/bin/sh\nexit 99\n"), 0700); err != nil {
		t.Fatal(err)
	}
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
