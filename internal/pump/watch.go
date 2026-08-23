package pump

import (
	"context"
	"sync/atomic"
	"time"
)

func WatchHold(ctx context.Context, d time.Duration, fired *atomic.Bool) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		// 撤令即时打断；取消路径禁写触发位，舱门不得因迟到的取消被误触发。
		return ctx.Err()
	case <-t.C:
		fired.Store(true)
		return nil
	}
}
