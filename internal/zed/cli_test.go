package zed

import (
	"os"
	"testing"
)

func TestAbbreviateHome(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home dir")
	}

	cases := []struct {
		in, want string
	}{
		{home + "/projects/foo", "~/projects/foo"},
		{"/tmp/x", "/tmp/x"},
		{home, "~"},
	}
	for _, tc := range cases {
		if got := abbreviateHome(tc.in); got != tc.want {
			t.Errorf("abbreviateHome(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestBaseName(t *testing.T) {
	if got := baseName("/a/b/c"); got != "c" {
		t.Errorf("baseName = %q, want c", got)
	}
}

func TestJoinStrings(t *testing.T) {
	if got := joinStrings([]string{"a", "b", "c"}, " · "); got != "a · b · c" {
		t.Errorf("joinStrings = %q", got)
	}
	if got := joinStrings(nil, ","); got != "" {
		t.Errorf("empty joinStrings = %q", got)
	}
}
