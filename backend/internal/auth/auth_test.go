package auth

import (
	"testing"
	"time"
)

func TestNormalizePhone(t *testing.T) {
	valid := map[string]string{"0812345678": "0812345678", "081-234-5678": "0812345678", " 09 1234 5678 ": "0912345678", "0612345678": "0612345678"}
	for in, want := range valid {
		got, err := NormalizePhone(in)
		if err != nil || got != want {
			t.Errorf("NormalizePhone(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "021234567", "0212345678", "081234567", "08123456789", "+66812345678", "08x2345678"} {
		if _, err := NormalizePhone(in); err != ErrInvalidPhone {
			t.Errorf("NormalizePhone(%q) err = %v, want ErrInvalidPhone", in, err)
		}
	}
}

func TestIssueAndVerifyToken(t *testing.T) {
	issuer := NewIssuer("test-secret-0123456789")
	token, err := issuer.Issue(42, "staff")
	if err != nil {
		t.Fatal(err)
	}
	id, err := issuer.Verify(token)
	if err != nil || id != 42 {
		t.Fatalf("Verify = %d, %v", id, err)
	}
	if _, err := NewIssuer("another-secret-0123456789").Verify(token); err != ErrInvalidToken {
		t.Errorf("token signed with another secret: err = %v", err)
	}
	if _, err := issuer.Verify("not-a-jwt"); err != ErrInvalidToken {
		t.Errorf("garbage token: err = %v", err)
	}
}

func TestTokenExpiresAfter12Hours(t *testing.T) {
	issuer := NewIssuer("test-secret-0123456789")
	start := time.Date(2026, 11, 30, 8, 0, 0, 0, time.UTC)
	issuer.now = func() time.Time { return start }
	token, _ := issuer.Issue(1, "citizen")
	issuer.now = func() time.Time { return start.Add(TokenTTL - time.Minute) }
	if _, err := issuer.Verify(token); err != nil {
		t.Errorf("token rejected before expiry: %v", err)
	}
	issuer.now = func() time.Time { return start.Add(TokenTTL + time.Minute) }
	if _, err := issuer.Verify(token); err != ErrInvalidToken {
		t.Errorf("expired token err = %v", err)
	}
}

func TestBearerToken(t *testing.T) {
	if got := BearerToken("Bearer abc"); got != "abc" {
		t.Errorf("got %q", got)
	}
	if got := BearerToken("bearer abc"); got != "abc" {
		t.Errorf("lowercase scheme got %q", got)
	}
	if got := BearerToken("Basic abc"); got != "" {
		t.Errorf("basic scheme got %q", got)
	}
}
