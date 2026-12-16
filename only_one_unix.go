//go:build unix

package utils

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"syscall"
)

func lockPidFile(name, path string) (func(), error) {
	for {
		f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0644)
		if err != nil {
			return nil, fmt.Errorf("failed to open pidfile at %s: %w", path, err)
		}

		if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
			f.Close()
			if errors.Is(err, syscall.EWOULDBLOCK) {
				return nil, fmt.Errorf("process %q is already running", name)
			}
			return nil, fmt.Errorf("failed to lock pidfile at %s: %w", path, err)
		}

		// 잠금을 얻는 사이 다른 프로세스가 cleanup으로 파일을 지웠다면
		// 지워진 파일을 잠근 것이므로 다시 시도한다
		if !samePath(f, path) {
			f.Close()
			continue
		}

		if err := f.Truncate(0); err != nil {
			f.Close()
			return nil, fmt.Errorf("failed to write pidfile at %s: %w", path, err)
		}
		if _, err := f.WriteAt([]byte(strconv.Itoa(os.Getpid())+"\n"), 0); err != nil {
			f.Close()
			return nil, fmt.Errorf("failed to write pidfile at %s: %w", path, err)
		}

		cleanup := func() {
			// 잠금을 쥔 상태에서 지운 뒤 닫는다 (닫으면 잠금 해제)
			_ = os.Remove(path)
			_ = f.Close()
		}
		return cleanup, nil
	}
}

func samePath(f *os.File, path string) bool {
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	pi, err := os.Stat(path)
	if err != nil {
		return false
	}
	return os.SameFile(fi, pi)
}
