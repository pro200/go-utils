package utils_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/pro200/go-utils"
)

func TestOnlyOne(t *testing.T) {
	name := fmt.Sprintf("go-utils-test-%d", os.Getpid())

	cleanup, err := utils.OnlyOne(name)
	if err != nil {
		t.Fatal(err)
	}

	// 잠금을 쥔 동안에는 두 번째 획득이 실패해야 한다
	if c2, err := utils.OnlyOne(name); err == nil {
		c2()
		t.Fatal("second OnlyOne should fail while the first holds the lock")
	}

	cleanup()

	// 해제 후에는 다시 획득할 수 있어야 한다
	cleanup, err = utils.OnlyOne(name)
	if err != nil {
		t.Fatal(err)
	}
	cleanup()
}

func TestOnlyOneInvalidName(t *testing.T) {
	for _, name := range []string{"", "../x", `a\b`} {
		if _, err := utils.OnlyOne(name); err == nil {
			t.Errorf("OnlyOne(%q) should fail", name)
		}
	}
}
