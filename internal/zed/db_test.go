package zed

import (
	"encoding/binary"
	"reflect"
	"testing"
)

func TestSplitPaths(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want []string
	}{
		{"empty", "", nil},
		{"single", "/a/b", []string{"/a/b"}},
		{"multi newline", "/a\n/b\n/c", []string{"/a", "/b", "/c"}},
		{"trailing newline", "/a\n/b\n", []string{"/a", "/b"}},
		{"whitespace entries", "  /a  \n\n  /b  ", []string{"/a", "/b"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := splitPaths(tc.in)
			if len(got) == 0 && len(tc.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("splitPaths(%q) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

func TestDecodeBlobPaths(t *testing.T) {
	paths := []string{"/a", "/home/user/project"}

	buf := make([]byte, 8)
	binary.LittleEndian.PutUint64(buf, uint64(len(paths)))
	for _, p := range paths {
		l := make([]byte, 8)
		binary.LittleEndian.PutUint64(l, uint64(len(p)))
		buf = append(buf, l...)
		buf = append(buf, []byte(p)...)
	}

	got, err := decodeBlobPaths(buf)
	if err != nil {
		t.Fatalf("decodeBlobPaths: %v", err)
	}
	if !reflect.DeepEqual(got, paths) {
		t.Fatalf("got %v, want %v", got, paths)
	}
}

func TestDecodeBlobPaths_Truncated(t *testing.T) {
	if _, err := decodeBlobPaths([]byte{0x01}); err == nil {
		t.Fatal("expected error for short blob")
	}
}
