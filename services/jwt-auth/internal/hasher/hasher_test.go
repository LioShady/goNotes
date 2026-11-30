package hasher

import (
	"testing"
)

func TestHasher(t *testing.T) {
	h := New(4)
	password := "my-secret-password"

	hash, err := h.Hash(password)
	if err != nil {
		t.Fatalf("failed to hash: %v", err)
	}

	if hash == password {
		t.Fatal("hash should not match raw password")
	}

	if !h.Verify(hash, password) {
		t.Error("verify should succeed for valid password")
	}

	if h.Verify(hash, "wrong-password") {
		t.Error("verify should fail for invalid password")
	}
}

func TestGenerateOpaqueToken(t *testing.T) {
	token1, err := GenerateOpaqueToken(32)
	if err != nil {
		t.Fatal(err)
	}
	if len(token1) == 0 {
		t.Fatal("token is empty")
	}

	token2, _ := GenerateOpaqueToken(32)
	if token1 == token2 {
		t.Fatal("tokens should be unique")
	}
}

func TestHMACSHA256Base64URL(t *testing.T) {
	pepper := []byte("secret-pepper")
	val := "some-value"

	res1 := HMACSHA256Base64URL(val, pepper)
	res2 := HMACSHA256Base64URL(val, pepper)

	if res1 != res2 {
		t.Error("HMAC should be deterministic")
	}

	res3 := HMACSHA256Base64URL(val, []byte("other-pepper"))
	if res1 == res3 {
		t.Error("HMAC should differ for different peppers")
	}
}
