package utils_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pro200/go-utils"
)

func todayLog(dir, name string) string {
	return filepath.Join(dir, name+"-"+time.Now().Format("2006-01-02")+".log")
}

func TestLogger(t *testing.T) {
	dir := t.TempDir()
	logger, err := utils.NewLogger("hello", dir, 10)
	if err != nil {
		t.Fatal(err)
	}
	logger.Info("info msg")
	logger.Warn("warn msg")
	logger.Error("error msg")
	logger.Close()

	b, err := os.ReadFile(todayLog(dir, "hello"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	for _, want := range []string{"INFO: ", "info msg", "WARN: ", "warn msg", "ERROR: ", "error msg"} {
		if !strings.Contains(got, want) {
			t.Errorf("log missing %q:\n%s", want, got)
		}
	}
	// Lshortfile은 래퍼(logger.go)가 아니라 호출한 쪽을 가리켜야 한다
	if !strings.Contains(got, "logger_test.go:") || strings.Contains(got, "logger.go:") {
		t.Errorf("error log should point to caller:\n%s", got)
	}
}

func TestLoggerNil(t *testing.T) {
	var l *utils.Logger
	if err := l.Info("x"); err == nil {
		t.Error("nil logger should return error")
	}
	l.Close()
}

func TestLoggerCleanup(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{
		"app-2020-01-01.log",
		"app-2020-01-02.log",
		"app-2020-01-03.log",
		"app-server-2019-01-01.log", // 다른 로거의 파일
		"app-notes.log",             // 형식이 다른 파일
	} {
		if err := os.WriteFile(filepath.Join(dir, f), nil, 0644); err != nil {
			t.Fatal(err)
		}
	}

	logger, err := utils.NewLogger("app", dir, 2)
	if err != nil {
		t.Fatal(err)
	}
	logger.Close()

	entries, _ := os.ReadDir(dir)
	var got []string
	for _, e := range entries {
		got = append(got, e.Name())
	}
	want := []string{
		"app-2020-01-03.log",
		filepath.Base(todayLog(dir, "app")),
		"app-notes.log",
		"app-server-2019-01-01.log",
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("files after cleanup\n got: %v\nwant: %v", got, want)
	}
}
