package config

import (
	"strings"
	"testing"
)

func TestCommitSubject_PlainIsUnchanged(t *testing.T) {
	c := &Config{}
	c.applyDefaults()
	for _, tc := range [][3]string{
		{"Add hello", "Add hello", " (#12)"},
		{"Add hello", "Revise #12", ""},
		{"Add hello", "Fix the checks", " (#12)"},
		{"feat: hello", "Address review round 2", " (#12)"},
	} {
		if got := c.CommitSubject(tc[0], tc[1], tc[2]); got != tc[1]+tc[2] {
			t.Errorf("%q: got %q", tc, got)
		}
	}
}

// Each subject must pass @commitlint/config-conventional: a type from its list, a lower-case
// type and scope, a subject that does not start with a capital, no full stop, 100 characters.
func TestCommitSubject_Conventional(t *testing.T) {
	c := &Config{CommitStyle: "conventional"}
	title := "i18n DataDashSortDiscoverGame (full-component, G3-5)"
	for _, tc := range []struct{ title, what, suffix, want string }{
		{title, title, " (#174)", "chore: i18n DataDashSortDiscoverGame (full-component, G3-5) (#174)"},
		{"chore(ci): wire or delete orphaned scripts", "chore(ci): wire or delete orphaned scripts", " (#175)",
			"chore(ci): wire or delete orphaned scripts (#175)"},
		{"chore(ci): wire it", "Revise #175", "", "chore(ci): revise #175"},
		{"Feat(UI)!: Drop the old menu.", "Feat(UI)!: Drop the old menu.", " (#3)", "feat(ui)!: drop the old menu (#3)"},
		{"Feat(UI)!: Drop the old menu.", "Address review round 2", " (#3)", "feat(ui)!: address review round 2 (#3)"},
		{"Add hello", "Add hello", " (#12)", "chore: add hello (#12)"},
		{"Add hello", "Fix the checks", " (#12)", "chore: fix the checks (#12)"},
		{"API keys leak in logs", "API keys leak in logs", " (#4)", "chore: api keys leak in logs (#4)"},
		{"WIP: tidy", "WIP: tidy", " (#5)", "chore: wip: tidy (#5)"},
		{"DataDash  crashes\non load", "DataDash  crashes\non load", " (#6)", "chore: dataDash crashes on load (#6)"},
		{"`Login` button", "`Login` button", " (#7)", "chore: `Login` button (#7)"},
		{"feat:", "feat:", " (#8)", "feat: change (#8)"},
	} {
		if got := c.CommitSubject(tc.title, tc.what, tc.suffix); got != tc.want {
			t.Errorf("%q, %q: got %q, want %q", tc.title, tc.what, got, tc.want)
		}
	}
	long := strings.Repeat("translate the dashboard ", 10)
	got := c.CommitSubject(long, long, " (#174)")
	if utf16Len(got) > headerLimit || !strings.HasSuffix(got, "... (#174)") || !strings.HasPrefix(got, "chore: translate") {
		t.Errorf("%d characters: %q", utf16Len(got), got)
	}
	wide := strings.Repeat("😀", 60)
	if got := c.CommitSubject(wide, wide, " (#1)"); utf16Len(got) > headerLimit {
		t.Errorf("%d UTF-16 units: %q", utf16Len(got), got)
	}
}

func TestValidate_CommitStyle(t *testing.T) {
	c := &Config{CommitStyle: "loud"}
	c.applyDefaults()
	if err := c.Validate(); err == nil || !strings.Contains(err.Error(), `commit_style "loud"`) {
		t.Fatalf("got %v", err)
	}
}
