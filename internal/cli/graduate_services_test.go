package cli

import (
	"os"
	"strings"
	"testing"
)

func TestCertificateTypesCommand(t *testing.T) {
	for _, tc := range []struct {
		name   string
		reply  string
		state  string
		code   int
		finish bool
	}{
		{"available types", `{"state":"ok","types":["合成证明甲"],"name":"合成姓名","space":11,"new_space":true}`, "ok", 0, true},
		{"empty list is unverified", `{"state":"ok","types":[],"space":11,"new_space":true}`, "certificate_unverified", 1, true},
		{"duplicate options are unverified", `{"state":"ok","types":["同一类型","同一类型"],"space":11,"new_space":false}`, "certificate_unverified", 1, false},
		{"login space is kept", `{"state":"login_required","space":11,"new_space":true}`, "login_required", 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			logfile := stubGradesBrowser(t, tc.reply)
			body := readResult(t, tc.code, "academic", "certificate-types")
			if body["state"] != tc.state {
				t.Fatal(body)
			}
			if _, present := body["name"]; present {
				t.Fatal("forwarded a field unrelated to certificate types")
			}
			if tc.state == "ok" && (body["scope"] != "account_certificate_types" || body["count"] != float64(1)) {
				t.Fatal(body)
			}
			if tc.state == "login_required" && body["space"] != float64(11) {
				t.Fatal(body)
			}
			if _, present := body["types"]; tc.state != "ok" && present {
				t.Fatal(body)
			}
			calls, err := os.ReadFile(logfile)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Count(string(calls), "\n") == 2; got != tc.finish {
				t.Fatalf("finished task space = %t, want %t", got, tc.finish)
			}
		})
	}
}

func TestAcademicLecturesSchemaAndValidation(t *testing.T) {
	body := readResult(t, 0, "schema", "academic", "lectures")
	if body["effect"] != "read" || body["authentication"] != "none" {
		t.Fatal(body)
	}
	for _, flag := range []string{"--days", "--limit"} {
		if code, _, _ := invoke("academic", "lectures", flag, "-1"); code != 2 {
			t.Fatalf("academic lectures accepted %s -1", flag)
		}
	}
}

func TestGraduationGuidesReportEntryScope(t *testing.T) {
	for _, command := range []string{"degree-progress", "blind-review"} {
		body := readResult(t, 0, "academic", command)
		if body["state"] != "ok" || body["scope"] != "official_entry_guide" || len(body["sources"].([]any)) == 0 {
			t.Fatal(body)
		}
	}
}
