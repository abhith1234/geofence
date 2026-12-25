package ratelimit

import "testing"

func TestAllowBurstThenDeny(t *testing.T) {
	l := New(1, 2)
	for i := 0; i < 2; i++ {
		if ok, _ := l.Allow("veh_1"); !ok {
			t.Fatalf("request %d within burst should be allowed", i+1)
		}
	}
	ok, retry := l.Allow("veh_1")
	if ok {
		t.Fatal("request beyond burst should be denied")
	}
	if retry < 1 {
		t.Fatalf("retryAfter = %d, want >= 1", retry)
	}
}

func TestKeysAreIndependent(t *testing.T) {
	l := New(1, 1)
	if ok, _ := l.Allow("a"); !ok {
		t.Fatal("a first request should pass")
	}
	if ok, _ := l.Allow("b"); !ok {
		t.Fatal("b should have its own bucket")
	}
}

func TestNilLimiterAllowsAll(t *testing.T) {
	var l *Limiter
	if ok, _ := l.Allow("x"); !ok {
		t.Fatal("nil limiter must allow")
	}
	if New(0, 5) != nil {
		t.Fatal("rps <= 0 should disable limiting")
	}
}
