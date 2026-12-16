package utils

import (
	"fmt"
	"strings"
	"time"
)

// "19771029"형식 받아 time.Time으로 변환
func ParseTime(str string) (time.Time, error) {
	// 지원할 날짜 포맷들 (Go는 레퍼런스 타임 "Mon Jan 2 15:04:05 MST 2006" 기반)
	layouts := []string{
		"060102",              // yymmdd
		"060102150405",        // yymmddHHMMSS
		"20060102150405",      // yyyymmddHHMMSS
		"2006-01-02",          // yyyy-mm-dd
		"2006/01/02",          // yyyy/mm/dd
		"20060102",            // yyyymmdd
		"2006-01-02 15:04:05", // yyyy-mm-dd HH:MM:SS
		time.RFC3339,          // 2006-01-02T15:04:05Z07:00
	}

	var t time.Time
	var err error
	for _, layout := range layouts {
		t, err = time.Parse(layout, str)
		if err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("지원되지 않는 날짜 형식: %s", str)
}

// strftime 스타일 토큰 → Go 레퍼런스 레이아웃
var timeTokens = map[byte]string{
	'Y': "2006", // 4자리 연도
	'y': "06",   // 2자리 연도
	'm': "01",   // 월
	'd': "02",   // 일
	'H': "15",   // 시 (00~23)
	'I': "03",   // 시 (01~12)
	'p': "PM",   // AM/PM
	'M': "04",   // 분
	'S': "05",   // 초
}

// TimeFormat은 "%Y-%m-%d %H:%M:%S" 같은 strftime 스타일 layout으로 t를 포맷한다.
// %Y %y %m %d %H %I %p %M %S 를 지원하고 "%%"는 "%"로 출력한다.
// 토큰 외의 글자는 그대로 출력된다 (예: "%Y년 1회차" → "2025년 1회차").
//
// 하위 호환: layout에 '%'가 하나도 없으면 Go 레이아웃("2006-01-02")으로 간주한다.
func TimeFormat(t time.Time, layout string) string {
	if !strings.Contains(layout, "%") {
		return t.Format(layout)
	}

	var b strings.Builder
	for i := 0; i < len(layout); i++ {
		if layout[i] != '%' || i+1 >= len(layout) {
			b.WriteByte(layout[i])
			continue
		}
		next := layout[i+1]
		if goLayout, ok := timeTokens[next]; ok {
			b.WriteString(t.Format(goLayout))
			i++
		} else if next == '%' {
			b.WriteByte('%')
			i++
		} else {
			b.WriteByte('%') // 모르는 토큰은 그대로 둔다
		}
	}
	return b.String()
}

// 날짜 문자열을 받아 time.Time으로 변환 후 layout으로 포멧팅
// 입력 형식은 ParseTime이 지원하는 형식 중 하나 (yymmdd, yyyymmdd, yyyy-mm-dd, RFC3339 등)
// layout 기본값: "%Y-%m-%d %H:%M:%S"
func ParseTimeFormat(str string, layout ...string) (string, error) {
	t, err := ParseTime(str)
	if err != nil {
		return "", err
	}

	_layout := "%Y-%m-%d %H:%M:%S"
	if len(layout) > 0 {
		_layout = layout[0]
	}

	return TimeFormat(t, _layout), nil
}
