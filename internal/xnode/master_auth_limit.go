package xnode

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	authLimitMaxFailures = 10
	authLimitWindow      = time.Minute
	authLimitMaxKeys     = 4096
)

type authFailEntry struct {
	failures  int
	resetAt   time.Time
	blockedTo time.Time
}

// masterAuthLimiter protects Master.ServeHTTP from PostgreSQL pool exhaustion
// by throttling repeated invalid Bearer token attempts per client IP with backoff.
type masterAuthLimiter struct {
	mu      sync.Mutex
	entries map[string]*authFailEntry
}

func newMasterAuthLimiter() *masterAuthLimiter {
	return &masterAuthLimiter{entries: map[string]*authFailEntry{}}
}

func (l *masterAuthLimiter) Allow(ip string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	entry := l.entries[ip]
	if entry == nil {
		return true
	}
	if now.Before(entry.blockedTo) {
		return false
	}
	if now.After(entry.resetAt) {
		delete(l.entries, ip)
	}
	return true
}

func (l *masterAuthLimiter) RecordFailure(ip string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.entries) >= authLimitMaxKeys {
		for k, v := range l.entries {
			if now.After(v.resetAt) && now.After(v.blockedTo) {
				delete(l.entries, k)
			}
		}
		if len(l.entries) >= authLimitMaxKeys {
			return
		}
	}
	entry := l.entries[ip]
	if entry == nil || now.After(entry.resetAt) {
		entry = &authFailEntry{resetAt: now.Add(authLimitWindow)}
		l.entries[ip] = entry
	}
	entry.failures++
	if entry.failures >= authLimitMaxFailures {
		shift := min(entry.failures-authLimitMaxFailures, 5)
		entry.blockedTo = now.Add(time.Duration(1<<shift) * 15 * time.Second)
	}
}

func (l *masterAuthLimiter) RecordSuccess(ip string) {
	l.mu.Lock()
	delete(l.entries, ip)
	l.mu.Unlock()
}

func masterClientIP(r *http.Request) string {
	if cf := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); cf != "" {
		return cf
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}
