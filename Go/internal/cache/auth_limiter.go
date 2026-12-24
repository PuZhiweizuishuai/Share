package cache

import (
	"sync"
	"time"
)

// AuthLimiter 登录 / 注册接口基于 IP 的失败限流（内存实现）。
// 同一 IP 在统计窗口内失败次数达到阈值后封禁一段时间，
// 封禁期内登录与注册接口均拒绝访问；认证成功后清零该 IP 的失败计数。
type AuthLimiter struct {
	mu          sync.Mutex
	entries     map[string]*authEntry
	maxFailures int
	failWindow  time.Duration
	banDuration time.Duration
}

type authEntry struct {
	failures     int
	windowStart  time.Time
	blockedUntil time.Time
}

// NewAuthLimiter 创建限流器。
// maxFailures 为触发封禁的失败次数（默认 3），banDuration 为封禁时长（默认 1 小时），
// failWindow 为失败次数统计窗口（默认 1 小时，窗口内未达阈值则重新计数）。
func NewAuthLimiter(maxFailures int, banDuration, failWindow time.Duration) *AuthLimiter {
	if maxFailures <= 0 {
		maxFailures = 3
	}
	if banDuration <= 0 {
		banDuration = time.Hour
	}
	if failWindow <= 0 {
		failWindow = time.Hour
	}
	return &AuthLimiter{
		entries:     make(map[string]*authEntry),
		maxFailures: maxFailures,
		failWindow:  failWindow,
		banDuration: banDuration,
	}
}

// Blocked 判断 IP 当前是否处于封禁期，并返回剩余封禁时长。
func (l *AuthLimiter) Blocked(ip string) (bool, time.Duration) {
	if ip == "" {
		return false, 0
	}
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.entries[ip]
	if !ok {
		return false, 0
	}
	if !e.blockedUntil.IsZero() {
		if now.Before(e.blockedUntil) {
			return true, e.blockedUntil.Sub(now)
		}
		// 封禁到期，重新开始计数
		delete(l.entries, ip)
		return false, 0
	}
	if now.Sub(e.windowStart) >= l.failWindow {
		delete(l.entries, ip)
	}
	return false, 0
}

// Fail 记录一次认证失败，返回本次是否触发封禁（达到失败次数阈值）。
func (l *AuthLimiter) Fail(ip string) bool {
	if ip == "" {
		return false
	}
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.entries[ip]
	if ok {
		if !e.blockedUntil.IsZero() {
			// 仍在封禁期内：不重复累计，也不延长封禁
			if now.Before(e.blockedUntil) {
				return false
			}
			e = nil
		} else if now.Sub(e.windowStart) >= l.failWindow {
			e = nil
		}
	}
	if e == nil {
		e = &authEntry{windowStart: now}
		l.entries[ip] = e
	}
	e.failures++
	if e.failures >= l.maxFailures {
		e.failures = 0
		e.blockedUntil = now.Add(l.banDuration)
		return true
	}
	return false
}

// Reset 认证成功后清零该 IP 的失败计数与封禁状态。
func (l *AuthLimiter) Reset(ip string) {
	if ip == "" {
		return
	}
	l.mu.Lock()
	delete(l.entries, ip)
	l.mu.Unlock()
}

// Clean 清理已过期（封禁到期或统计窗口结束）的记录，避免内存随 IP 数量无限增长。
func (l *AuthLimiter) Clean() {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	for ip, e := range l.entries {
		if !e.blockedUntil.IsZero() {
			if !now.Before(e.blockedUntil) {
				delete(l.entries, ip)
			}
			continue
		}
		if now.Sub(e.windowStart) >= l.failWindow {
			delete(l.entries, ip)
		}
	}
}
