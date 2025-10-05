package security

import "testing"

func TestVerifyJWT(t *testing.T) {
	r, err := VerifyJWT("dummy")
	if err != nil || !r.Allowed {
		t.Fatal("expected allowed")
	}
}
