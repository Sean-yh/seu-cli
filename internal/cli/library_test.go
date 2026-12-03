package cli

import (
	"slices"
	"testing"
)

func TestLibraryLoansMarker(t *testing.T) {
	result := surveyBrowserScript(t, readLibrary, `
location = { origin: loansOrigin, pathname: loansListPath };
const options = { origin: loansOrigin, listPath: loansListPath, emptyText: loansEmptyText,
  titleHeaders: loansTitleHeaders, borrowHeaders: loansBorrowHeaders, dueHeaders: loansDueHeaders };
const frame = markers => node("当前借阅 借阅历史 " + loansEmptyText, {},
  { "strong.iconerr": markers });
document = node("", {}, { "#mainbox": [frame([node(loansEmptyText)])] });
const empty = loansView(options).state;
document = node("", {}, { "#mainbox": [frame([])] });
const withoutMarker = loansView(options).state;
console.log(JSON.stringify({empty, withoutMarker}));
`)
	if result["empty"] != "empty" || result["withoutMarker"] == "empty" {
		t.Fatal(result)
	}
}

func TestLibraryAlreadyExpandedMenu(t *testing.T) {
	result := surveyBrowserScript(t, readLibrary, `
let clicks = 0;
const page = { evaluate: async fn => {
  if (fn === libraryRoute) return { origin: roomsOrigin, path: "/" };
  return { menuMatches: [0], menuOpen: true,
    campusMatches: [{ expanded: true, index: 1, items: ["测试研修间"] }] };
}, click: async () => { clicks++; } };
const outcome = await readRooms(page, "九龙湖校区", 2500);
console.log(JSON.stringify({state: outcome.state, clicks}));
`)
	if result["state"] != "ok" || result["clicks"] != float64(0) {
		t.Fatal(result)
	}
}

func TestLibraryUnoccupiedWindows(t *testing.T) {
	window := libraryWindow{Start: "08:00", End: "22:00"}
	segments := []librarySegment{
		{Kind: "reserved", Start: "12:00", End: "14:00"},
		{Kind: "unavailable", Start: "08:00", End: "10:00"},
		{Kind: "reserved", Start: "09:00", End: "09:30"},
	}
	want := []libraryWindow{{Start: "10:00", End: "12:00"}, {Start: "14:00", End: "22:00"}}
	if got := unoccupiedWindows(window, segments); !slices.Equal(got, want) {
		t.Fatal(got)
	}
	segments[0].Kind = "unverified"
	if got := unoccupiedWindows(window, segments); got != nil {
		t.Fatal(got)
	}
}

func TestLibraryLoanDueDate(t *testing.T) {
	stubRepairHistoryBrowser(t, `{"state":"ok","headers":["题名","借阅日期","应还日期"],`+
		`"records":[{"title":"测试书目","borrow_date":"2026-01-01","due_date":"2026-02-01"}]}`)
	data := readResult(t, 0, "library", "loans")
	if data["count"] != float64(1) {
		t.Fatal(data)
	}
	if due := data["records"].([]any)[0].(map[string]any)["due_date"]; due != "2026-02-01" {
		t.Fatal(due)
	}
}
