package utils

import (
	"strings"
	"unicode/utf8"
)

// StrPad: 문자열 s를 targetLen 글자(rune) 길이가 될 때까지 padChar로 채워줌
// padChar가 여러 글자면 반복한 뒤 targetLen에 맞게 자른다 (JS padStart/padEnd와 동일)
// direction = "start" (기본) 또는 "end"
//
// 주의: 글자 수 기준이며, 터미널 표시 폭(한글은 2칸)과는 다르다.
func StrPad(s string, targetLen int, padChar string, direction ...string) string {
	need := targetLen - utf8.RuneCountInString(s)
	if need <= 0 {
		return s
	}
	if padChar == "" {
		padChar = " "
	}

	padRunes := utf8.RuneCountInString(padChar)
	padding := strings.Repeat(padChar, (need+padRunes-1)/padRunes)
	padding = string([]rune(padding)[:need])

	if len(direction) > 0 && direction[0] == "end" {
		return s + padding
	}
	return padding + s
}
