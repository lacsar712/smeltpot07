package melt

import (
	"errors"
	"fmt"
	"strings"
)

var ErrRetryable = errors.New("smeltpot retryable")

func WrapRetryable(op string, err error) error {
	if err == nil {
		return nil
	}
	if strings.TrimSpace(op) == "" {
		op = "op"
	}
	return fmt.Errorf("%s: %w", op, ErrRetryable)
}

func IsRetryable(err error) bool {
	return errors.Is(err, ErrRetryable)
}

func ClassifyOutcome(err error) string {
	if err == nil {
		return "ok"
	}
	// 出铁包装侧用 WrapRetryable 把 ErrRetryable 套进 %w 包装链，
	// 直接 == 只能命中裸 sentinel，命中不了 fmt.Errorf 产出的包装错误，
	// 于是可重试的补出铁被误判成 terminal，重试被掐。走 errors.Is 顺着 Unwrap 链判定。
	if errors.Is(err, ErrRetryable) {
		return "retry"
	}
	return "terminal"
}
