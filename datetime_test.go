package utils_test

import (
	"testing"
	"time"

	"github.com/pro200/go-utils"
)

func TestDatetime(t *testing.T) {
	if _, err := utils.ParseTime("20251029122304"); err != nil {
		t.Error(err)
	}
	if _, err := utils.ParseTime("2025/13/01"); err == nil {
		t.Error("invalid date should fail")
	}

	for _, layout := range [][]string{{"%Y-%m-%d %H:%M:%S"}, nil} {
		str, err := utils.ParseTimeFormat("20251029122304", layout...)
		if err != nil || str != "2025-10-29 12:23:04" {
			t.Errorf("ParseTimeFormat(layout=%v) = %q, %v", layout, str, err)
		}
	}
}

func TestTimeFormat(t *testing.T) {
	tm := time.Date(2025, 1, 2, 15, 4, 5, 0, time.UTC)
	tests := []struct{ layout, want string }{
		{"%Y%m%d%H%M%S", "20250102150405"},
		{"%Y-%m-%d (1회차)", "2025-01-02 (1회차)"}, // 리터럴 숫자는 그대로
		{"%y/%m/%d %I:%M %p", "25/01/02 03:04 PM"},
		{"100%% %Y", "100% 2025"},
		{"%Q %Y %", "%Q 2025 %"},                 // 모르는 토큰과 끝의 %는 그대로
		{"2006-01-02 15:04", "2025-01-02 15:04"}, // '%' 없으면 Go 레이아웃
	}
	for _, tt := range tests {
		if got := utils.TimeFormat(tm, tt.layout); got != tt.want {
			t.Errorf("TimeFormat(%q) = %q, want %q", tt.layout, got, tt.want)
		}
	}
}
