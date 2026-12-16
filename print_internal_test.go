package utils

import (
	"bufio"
	"strings"
	"testing"
)

func TestReadLine(t *testing.T) {
	r := bufio.NewReader(strings.NewReader("hello world\r\n\n  /path/with space  \nlast"))
	for _, want := range []string{"hello world", "", "/path/with space", "last", ""} {
		if got := readLine(r); got != want {
			t.Errorf("readLine() = %q, want %q", got, want)
		}
	}
}
