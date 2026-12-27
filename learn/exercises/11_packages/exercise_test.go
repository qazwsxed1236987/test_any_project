package ex11

import "testing"

func TestWithCommas(t *testing.T) {
	for in, want := range map[string]string{"7": "7", "999": "999", "1000": "1,000", "12345": "12,345"} {
		if got := withCommas(in); got != want {
			t.Errorf("withCommas(%q) = %q,預期 %q", in, got, want)
		}
	}
}

func TestFormat(t *testing.T) {
	for in, want := range map[int]string{0: "$0", 35: "$35", 1234567: "$1,234,567"} {
		if got := Format(in); got != want {
			t.Errorf("Format(%d) = %q,預期 %q", in, got, want)
		}
	}
}
