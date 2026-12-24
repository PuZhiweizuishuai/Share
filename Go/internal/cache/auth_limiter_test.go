package cache

import (
	"testing"
	"time"
)

func TestAuthLimiterBlocksAfterMaxFailures(t *testing.T) {
	l := NewAuthLimiter(3, 200*time.Millisecond, time.Second)
	ip := "10.0.0.1"

	if blocked, _ := l.Blocked(ip); blocked {
		t.Fatalf("初始状态不应被封禁")
	}
	for i := 1; i <= 2; i++ {
		if l.Fail(ip) {
			t.Fatalf("第 %d 次失败不应触发封禁", i)
		}
		if blocked, _ := l.Blocked(ip); blocked {
			t.Fatalf("第 %d 次失败后不应被封禁", i)
		}
	}
	if !l.Fail(ip) {
		t.Fatalf("第 3 次失败应触发封禁")
	}
	blocked, remaining := l.Blocked(ip)
	if !blocked {
		t.Fatalf("达到阈值后应处于封禁期")
	}
	if remaining <= 0 || remaining > 200*time.Millisecond {
		t.Fatalf("剩余封禁时长不符合预期: %v", remaining)
	}

	// 封禁期内重复 Fail 不延长封禁、不重复触发
	if l.Fail(ip) {
		t.Fatalf("封禁期内 Fail 不应再次触发封禁")
	}
	if _, r2 := l.Blocked(ip); r2 > remaining {
		t.Fatalf("封禁时长不应被延长: before=%v after=%v", remaining, r2)
	}

	// 其他 IP 不受影响
	if blocked, _ := l.Blocked("10.0.0.2"); blocked {
		t.Fatalf("其他 IP 不应被封禁")
	}
	if l.Fail("10.0.0.2") {
		t.Fatalf("其他 IP 首次失败不应触发封禁")
	}

	// 封禁到期后自动解封
	time.Sleep(230 * time.Millisecond)
	if blocked, _ := l.Blocked(ip); blocked {
		t.Fatalf("封禁到期后应自动解除")
	}
}

func TestAuthLimiterResetOnSuccess(t *testing.T) {
	l := NewAuthLimiter(3, time.Hour, time.Hour)
	ip := "10.0.0.3"

	l.Fail(ip)
	l.Fail(ip)
	l.Reset(ip)

	if l.Fail(ip) || l.Fail(ip) {
		t.Fatalf("Reset 后前两次失败不应触发封禁")
	}
	if !l.Fail(ip) {
		t.Fatalf("Reset 后累计第三次失败应触发封禁")
	}
}

func TestAuthLimiterFailWindowExpires(t *testing.T) {
	l := NewAuthLimiter(3, time.Hour, 80*time.Millisecond)
	ip := "10.0.0.4"

	l.Fail(ip)
	l.Fail(ip)
	time.Sleep(110 * time.Millisecond)
	if l.Fail(ip) {
		t.Fatalf("统计窗口过期后应重新计数，不应触发封禁")
	}
	if blocked, _ := l.Blocked(ip); blocked {
		t.Fatalf("不应处于封禁期")
	}
}

func TestAuthLimiterClean(t *testing.T) {
	l := NewAuthLimiter(2, 40*time.Millisecond, 60*time.Millisecond)
	l.Fail("10.0.0.5")
	l.Fail("10.0.0.6")
	l.Fail("10.0.0.6") // 触发封禁

	l.Clean()
	if len(l.entries) != 2 {
		t.Fatalf("未过期记录不应被清理，当前 %d 条", len(l.entries))
	}

	time.Sleep(80 * time.Millisecond)
	l.Clean()
	if len(l.entries) != 0 {
		t.Fatalf("过期记录应被清理，当前 %d 条", len(l.entries))
	}
}

func TestAuthLimiterDefaults(t *testing.T) {
	l := NewAuthLimiter(0, 0, 0)
	if l.maxFailures != 3 || l.banDuration != time.Hour || l.failWindow != time.Hour {
		t.Fatalf("默认值应为 3 次 / 1 小时 / 1 小时，实际 %d / %v / %v", l.maxFailures, l.banDuration, l.failWindow)
	}
	// 空 IP 不记录不封禁
	if l.Fail("") || l.Fail("") || l.Fail("") {
		t.Fatalf("空 IP 不应触发封禁")
	}
}
