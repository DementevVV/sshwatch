package ssh

import "testing"

func TestShellQuote(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{"", "''"},
		{"abc", "'abc'"},
		{"a b", "'a b'"},
		{"a'b", "'a'\\''b'"},
		{"/tmp/ssh-upload-1", "'/tmp/ssh-upload-1'"},
	}

	for _, tc := range cases {
		got := shellQuote(tc.input)
		if got != tc.expected {
			t.Fatalf("shellQuote(%q) = %q, expected %q", tc.input, got, tc.expected)
		}
	}
}
