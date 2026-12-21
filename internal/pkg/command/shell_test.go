package command

import "testing"

func TestShellArg(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"", "''"},
		{"two words", "'two words'"},
		{"owner's repo", "'owner'\\''s repo'"},
		{"first\nsecond", "'first\nsecond'"},
	} {
		if got := shellArg(tc.input); got != tc.want {
			t.Errorf("shellArg(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}
