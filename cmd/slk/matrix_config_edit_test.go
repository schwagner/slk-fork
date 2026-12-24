package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// withMatrixAccounts sets the key wherever the file has (or lacks) it,
// leaving every other line alone.
func TestWithMatrixAccounts(t *testing.T) {
	const value = `accounts = ["a", "b"]`
	cases := []struct{ name, in, want string }{
		{"no file", "", "[matrix]\n" + value + "\n"},
		{"no table", "[general]\nx = 1\n\n", "[general]\nx = 1\n\n[matrix]\n" + value + "\n"},
		{"table without key", "[matrix] # mine\n\n[general]\n", "[matrix] # mine\n" + value + "\n\n[general]\n"},
		{"one-line key", "[matrix]\naccounts = [\"a\"] # first\nother = 1\n", "[matrix]\n" + value + "\nother = 1\n"},
		{"multi-line key", "[matrix]\naccounts = [\n  \"a\", # first\n  \"]x\",\n]\n[general]\n", "[matrix]\n" + value + "\n[general]\n"},
		{"key in another table", "[general]\naccounts = 1\n[matrix]\n", "[general]\naccounts = 1\n[matrix]\n" + value + "\n"},
		{"lookalike key", "[matrix]\naccounts_old = 1\n", "[matrix]\n" + value + "\naccounts_old = 1\n"},
	}
	for _, tc := range cases {
		var in []string
		if tc.in != "" {
			in = strings.Split(tc.in, "\n")
		}
		got := strings.Join(withMatrixAccounts(in, value), "\n")
		if got != tc.want {
			t.Errorf("%s:\ngot  %q\nwant %q", tc.name, got, tc.want)
		}
	}
}

// setMatrixAccounts writes a list that reads back, and refuses to write
// one that would not.
func TestSetMatrixAccounts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte("# mine\n[general]\ndownload_dir = \"~/x\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := setMatrixAccounts(path, []string{"home", `we"ird`}); err != nil {
		t.Fatal(err)
	}
	if err := setMatrixAccounts(path, []string{"home", `we"ird`, "work"}); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	want := "# mine\n[general]\ndownload_dir = \"~/x\"\n\n[matrix]\naccounts = [\"home\", \"we\\\"ird\", \"work\"]\n"
	if string(got) != want {
		t.Errorf("config:\ngot  %q\nwant %q", got, want)
	}

	// A dotted key at the top level is not under a [matrix] header: the
	// edit would assign matrix.accounts twice, so it must refuse.
	dotted := "matrix.accounts = [\"a\"]\n"
	if err := os.WriteFile(path, []byte(dotted), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := setMatrixAccounts(path, []string{"a", "b"}); err == nil {
		t.Error("dotted key: edited")
	}
	if got, _ := os.ReadFile(path); string(got) != dotted {
		t.Errorf("dotted key: file changed to %q", got)
	}
}
