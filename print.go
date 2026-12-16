package utils

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

func PrintVersion(version string) {
	if args := os.Args[1:]; len(args) >= 1 {
		if slices.Contains([]string{"-v", "version"}, args[0]) {
			fmt.Println(version)
			os.Exit(0)
		}
	}
}

func Exit(v ...any) {
	fmt.Print(v...)
	os.Exit(0)
}

func Exitf(format string, v ...any) {
	fmt.Printf(format, v...)
	os.Exit(0)
}

// stdin은 Input/Inputf가 공유한다. 버퍼링된 reader라서 호출마다 새로 만들면
// 미리 읽어둔 입력이 버려지므로 하나만 둔다.
var stdin = bufio.NewReader(os.Stdin)

// Input은 프롬프트를 출력하고 한 줄 전체를 읽어 앞뒤 공백을 제거해 반환한다.
func Input(v ...any) string {
	fmt.Print(v...)
	return readLine(stdin)
}

func Inputf(format string, v ...any) string {
	fmt.Printf(format, v...)
	return readLine(stdin)
}

func readLine(r *bufio.Reader) string {
	line, _ := r.ReadString('\n') // EOF면 읽은 데까지 반환
	return strings.TrimSpace(line)
}
