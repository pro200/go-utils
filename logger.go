package utils

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const logDateLayout = "2006-01-02"

type Logger struct {
	warn  *log.Logger
	info  *log.Logger
	error *log.Logger
	fpLog *os.File
}

// NewLogger는 dir/name-YYYY-MM-DD.log 파일에 기록하는 로거를 만든다.
// maxLogFiles: 보관할 로그 파일 개수 (오늘 파일 포함). 0 이하면 정리하지 않는다.
func NewLogger(name, dir string, maxLogFiles int) (*Logger, error) {
	if name == "" || strings.ContainsAny(name, `/\`) {
		return nil, fmt.Errorf("invalid logger name: %q", name)
	}

	// 디렉토리 생성 (없으면)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("log dir create failed: %w", err)
	}

	// 오늘 날짜 로그 파일 생성
	logFilePath := filepath.Join(dir, name+"-"+time.Now().Format(logDateLayout)+".log")

	fp, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return nil, err
	}

	logger := &Logger{
		fpLog: fp,
		info:  log.New(fp, "INFO: ", log.Ldate|log.Ltime),
		warn:  log.New(fp, "WARN: ", log.Ldate|log.Ltime),
		error: log.New(fp, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile),
	}

	// 정리 실패는 로깅 자체를 막을 이유가 아니므로 로그에만 남긴다
	if err := cleanupOldLogs(dir, name, maxLogFiles); err != nil {
		logger.warn.Println("old log cleanup failed:", err)
	}
	return logger, nil
}

// Output의 calldepth 2 = Info/Warn/Error를 호출한 쪽 위치 (Lshortfile용)
func (l *Logger) Info(message string) error {
	if l == nil || l.info == nil {
		return fmt.Errorf("declare logger before using Info")
	}
	return l.info.Output(2, message)
}

func (l *Logger) Warn(message string) error {
	if l == nil || l.warn == nil {
		return fmt.Errorf("declare logger before using Warn")
	}
	return l.warn.Output(2, message)
}

func (l *Logger) Error(message string) error {
	if l == nil || l.error == nil {
		return fmt.Errorf("declare logger before using Error")
	}
	return l.error.Output(2, message)
}

func (l *Logger) Close() {
	if l != nil && l.fpLog != nil {
		l.fpLog.Close()
	}
}

// cleanupOldLogs는 prefix-YYYY-MM-DD.log 형식에 정확히 맞는 파일만 대상으로,
// 최신 maxLog개를 남기고 나머지를 삭제한다.
func cleanupOldLogs(dir, prefix string, maxLog int) error {
	if maxLog <= 0 {
		return nil
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	var logFiles []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		date, ok := strings.CutPrefix(name, prefix+"-")
		if !ok {
			continue
		}
		date, ok = strings.CutSuffix(date, ".log")
		if !ok {
			continue
		}
		// "app-server-2025-01-01.log" 같은 다른 로거의 파일은 여기서 걸러진다
		if _, err := time.Parse(logDateLayout, date); err != nil {
			continue
		}
		logFiles = append(logFiles, name)
	}

	// 접두사가 같고 날짜 형식이 고정이므로 문자열 정렬 = 시간순 정렬
	sort.Strings(logFiles)

	for i := 0; i < len(logFiles)-maxLog; i++ {
		if err := os.Remove(filepath.Join(dir, logFiles[i])); err != nil {
			return err
		}
	}
	return nil
}
