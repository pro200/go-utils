package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// OnlyOne은 프로세스 인스턴스가 하나만 실행되도록 보장한다.
// OS 임시 디렉토리의 name.pid 파일에 배타적 잠금(flock)을 걸고 PID를 기록한다.
// 잠금은 프로세스가 비정상 종료돼도 커널이 해제하므로 stale pidfile 문제가 없다.
// 반환된 cleanup 함수는 프로세스 종료 시 호출하여 잠금을 풀고 pidfile을 정리해야 한다.
//
// 사용 예:
//
//	cleanup, err := utils.OnlyOne("myapp")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	defer cleanup()
func OnlyOne(name string) (cleanup func(), err error) {
	// path traversal 방어
	if name == "" || strings.ContainsAny(name, `/\`) {
		return nil, fmt.Errorf("invalid name: %q", name)
	}

	// /tmp 하드코딩 대신 OS 임시 디렉토리 사용 (TMPDIR 등 환경변수 존중)
	pidFilePath := filepath.Join(os.TempDir(), name+".pid")
	return lockPidFile(name, pidFilePath)
}
