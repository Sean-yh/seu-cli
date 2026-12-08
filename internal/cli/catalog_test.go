package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCatalog(t *testing.T) {
	want := map[string]int{"academic": 18, "library": 11, "administration": 8, "identity": 6, "finance": 5}
	got := map[string]int{}
	names := map[string]bool{}
	var entries []catalogService
	if err := json.Unmarshal(serviceCatalog, &entries); err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if names[entry.Name] || entry.Name == "" || entry.Entry == "" || entry.Read == "" {
			t.Fatalf("invalid catalog entry %q", entry.Name)
		}
		names[entry.Name] = true
		got[entry.Area]++
		for _, command := range entry.Commands {
			path := strings.Fields(strings.TrimPrefix(command, "seu-cli "))
			spec := readResult(t, 0, append([]string{"schema"}, path...)...)
			if spec["effect"] != "read" {
				t.Fatalf("catalog command %q should be read-only", command)
			}
		}
	}
	if len(got) != len(want) {
		t.Fatal(got)
	}
	for area, count := range want {
		result := readResult(t, 0, "catalog", "--area", area)
		if got[area] != count || result["count"] != float64(count) {
			t.Fatalf("%s: want %d entries, got %v", area, count, result["count"])
		}
	}
	single := readResult(t, 0, "catalog", "chatseu", "--area", "library")
	if single["count"] != float64(1) {
		t.Fatal(single)
	}
	miss := readResult(t, 0, "catalog", "ChatSEU", "--area", "identity")
	if miss["count"] != float64(0) || len(miss["services"].([]any)) != 0 {
		t.Fatal(miss)
	}
	if code, _, _ := invoke("catalog", "--area", "invalid"); code != 2 {
		t.Fatal("catalog accepted an unknown area")
	}
}
