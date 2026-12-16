package utils_test

import (
	"testing"

	"github.com/pro200/go-utils"
)

func TestStrPad(t *testing.T) {
	tests := []struct {
		s, pad, dir string
		n           int
		want        string
	}{
		{"1345", "0", "", 6, "001345"},
		{"1345", "0", "end", 6, "134500"},
		{"123456", "0", "", 4, "123456"},
		{"가", "*", "", 3, "**가"},
		{"1", "ab", "", 4, "aba1"},
		{"1", "ab", "end", 4, "1aba"},
		{"x", "", "", 3, "  x"},
		{"x", "가나", "", 4, "가나가x"},
	}
	for _, tt := range tests {
		var got string
		if tt.dir == "" {
			got = utils.StrPad(tt.s, tt.n, tt.pad)
		} else {
			got = utils.StrPad(tt.s, tt.n, tt.pad, tt.dir)
		}
		if got != tt.want {
			t.Errorf("StrPad(%q, %d, %q, %q) = %q, want %q", tt.s, tt.n, tt.pad, tt.dir, got, tt.want)
		}
	}
}
