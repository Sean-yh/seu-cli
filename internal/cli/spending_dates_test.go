package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestSpendingDateUsage(t *testing.T) {
	input := stubSpendingBrowser(t)
	for _, test := range []struct {
		name, diagnostic string
		flags            []string
	}{
		{"missing to", "to", []string{"--from=2024-02-29"}},
		{"missing from", "from", []string{"--to=2024-03-01"}},
		{"empty to", "--to", []string{"--from=2024-02-29", "--to="}},
		{"invalid calendar date", "--from", []string{"--from=2023-02-29", "--to=2024-03-01"}},
		{"noncanonical date", "--to", []string{"--from=2024-02-29", "--to=2024-03-1"}},
		{"reversed", "早于或等于", []string{"--from=2024-03-01", "--to=2024-02-29"}},
		{"explicit default days", "days", []string{"--days=7", "--from=2024-02-29", "--to=2024-03-01"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			code, output, diagnostic := invoke(append([]string{"spending"}, test.flags...)...)
			if code != 2 || output != "" || !strings.Contains(diagnostic, test.diagnostic) {
				t.Fatalf("status %d, stdout %q, stderr %q", code, output, diagnostic)
			}
		})
	}
	if reply := readResult(t, 1, "spending", "--days=0"); reply["state"] != "error" {
		t.Fatal(reply)
	}
	if _, err := os.Stat(input); !os.IsNotExist(err) {
		t.Fatalf("browser input was created or could not be checked: %v", err)
	}
}

func TestSpendingPeriods(t *testing.T) {
	input := stubSpendingBrowser(t)
	shanghai, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name, start, end string
		flags            []string
		days             int
	}{
		{name: "default seven days", days: 7},
		{name: "explicit days", flags: []string{"--days=2"}, days: 2},
		{name: "date range", flags: []string{"--from", "2024-02-29", "--to", "2024-03-01"}, start: "2024-02-29", end: "2024-03-01"},
		{name: "single day", flags: []string{"--from=2024-02-29", "--to=2024-02-29"}, start: "2024-02-29", end: "2024-02-29"},
	} {
		t.Run(test.name, func(t *testing.T) {
			before := time.Now().In(shanghai).Format(time.DateOnly)
			reply := readResult(t, 0, append([]string{"spending"}, test.flags...)...)
			after := time.Now().In(shanghai).Format(time.DateOnly)
			wire, err := os.ReadFile(input)
			if err != nil {
				t.Fatal(err)
			}
			var dates struct{ Start, End, Today, Yesterday string }
			encoded := strings.TrimSuffix(strings.TrimPrefix(string(wire), "const input = "), ";\n")
			if err := json.Unmarshal([]byte(encoded), &dates); err != nil {
				t.Fatal(err)
			}
			today, err := time.Parse(time.DateOnly, dates.Today)
			if err != nil || (dates.Today != before && dates.Today != after) || dates.Yesterday != today.AddDate(0, 0, -1).Format(time.DateOnly) {
				t.Fatalf("incorrect Shanghai date labels: %+v", dates)
			}
			start, end := test.start, test.end
			if test.days > 0 {
				start, end = today.AddDate(0, 0, 1-test.days).Format(time.DateOnly), dates.Today
			}
			period := reply["period"].(map[string]any)
			if dates.Start != start || dates.End != end || period["start"] != start || period["end"] != end || period["timezone"] != "Asia/Shanghai" {
				t.Fatalf("want %s to %s in Shanghai, browser input %+v, JSON period %v", start, end, dates, period)
			}
		})
	}
}

func TestSpendingPaginationDateRange(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is needed to run the embedded browser script")
	}
	const fixture = `
const input = {
  start: "2024-02-29", end: "2024-03-01", today: "2024-03-04", yesterday: "2024-03-03",
};
const pages = [
  [["测试今日", "-99.00", "", "今天 08:00:00"], ["测试昨日", "-99.00", "", "昨天 08:00:00"]],
  [["测试区间外", "-99.00", "", "2024-03-02 00:00:00"], ["测试止日", "-1.25", "", "2024-03-01 23:59:59"]],
  [["测试止日", "-2.25", "", "2024-03-01 00:00:00"], ["测试起日", "-3.50", "", "2024-02-29 00:00:00"]],
  [["测试退款", "+3.00", "", "2024-02-29 00:00:00"], ["测试区间外", "-99.00", "", "2024-02-28 23:59:59"]],
];
let pageIndex = -1;
const page = {
  async click() { pageIndex += 1; },
  async waitForFunction() {},
  async evaluate(_view, { pageNumber }) {
    if (pageNumber === 0) return {};
    if (pageNumber !== pageIndex + 1 || !pages[pageIndex]) throw new Error("Unexpected page");
    return { load: {}, total: 8, next: pageIndex + 1 < pages.length, rows: pages[pageIndex] };
  },
};
async function lookupTask() { return null; }
`
	cmd := exec.Command(node, "--input-type=module")
	cmd.Stdin = strings.NewReader(fixture + readSpending + "\nconsole.log(JSON.stringify(await readBilling(page)));\n")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("browser script: %v\n%s", err, output)
	}
	var reply struct {
		State   string
		Records []transaction
	}
	if err := json.Unmarshal(output, &reply); err != nil || reply.State != "ok" {
		t.Fatalf("browser script returned %q: %v", output, err)
	}
	var timestamps []string
	for _, row := range reply.Records {
		timestamps = append(timestamps, row.Date+" "+row.Time)
	}
	want := []string{"2024-03-01 23:59:59", "2024-03-01 00:00:00", "2024-02-29 00:00:00", "2024-02-29 00:00:00"}
	if !slices.Equal(timestamps, want) {
		t.Fatalf("got %v, want %v", timestamps, want)
	}
	report, err := summarizeSpending(reply.Records)
	if err != nil {
		t.Fatal(err)
	}
	if summary := report["summary"].(object); summary["spent"] != "7.00" || summary["income"] != "3.00" {
		t.Fatal(summary)
	}
}

func stubSpendingBrowser(t *testing.T) string {
	t.Helper()
	bin := t.TempDir()
	input := filepath.Join(bin, "input")
	const driver = `#!/bin/sh
IFS= read -r input
printf '%s\n' "$input" > "$SEU_SPENDING_TEST_INPUT"
cat > /dev/null
printf '%s\n' 'SEU_CLI_RESULT {"state":"ok","records":[]}'
`
	if err := os.WriteFile(filepath.Join(bin, "ego-browser"), []byte(driver), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SEU_SPENDING_TEST_INPUT", input)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return input
}
