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

func TestLooksLikePath(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"/Users/foo", true},
		{"~/projects", true},
		{"./rel", true},
		{"../rel", true},
		{"project-name", false},
		{"", false},
		{"my ~/path", false},
	}
	for _, tc := range cases {
		if got := LooksLikePath(tc.in); got != tc.want {
			t.Errorf("LooksLikePath(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestExpandPath(t *testing.T) {
	home, _ := os.UserHomeDir()
	cases := []struct {
		in, want string
	}{
		{"~", home},
		{"~/Library", home + "/Library"},
		{"/etc", "/etc"},
	}
	for _, tc := range cases {
		got, ok := ExpandPath(tc.in)
		if !ok {
			t.Errorf("ExpandPath(%q) failed", tc.in)
			continue
		}
		if got != tc.want {
			t.Errorf("ExpandPath(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestAbbreviate(t *testing.T) {
	home, _ := os.UserHomeDir()
	if got := Abbreviate(home + "/x"); got != "~/x" {
		t.Errorf("Abbreviate(home/x) = %q, want ~/x", got)
	}
	if got := Abbreviate("/tmp/y"); got != "/tmp/y" {
		t.Errorf("Abbreviate(/tmp/y) = %q", got)
	}
}
