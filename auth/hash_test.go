package auth

import "testing"

func TestHashPasswordAndVerify(t *testing.T) {
	hash := HashPassword("secret")
	if !VerifyPasswordMatchesHash("secret", hash) {
		t.Fatal("expected password to verify")
	}
	if VerifyPasswordMatchesHash("wrong", hash) {
		t.Fatal("expected wrong password to fail")
	}
	if VerifyPasswordMatchesHash("secret", "not-a-valid-hash") {
		t.Fatal("expected malformed hash to fail")
	}
}

func TestVerifySHA256Legacy(t *testing.T) {
	hash := HashPasswordSHA256("legacy")
	if !VerifyPasswordMatchesHash("legacy", hash) {
		t.Fatal("expected SHA256 legacy hash to verify")
	}
}

func TestHashPasswordUniqueSalts(t *testing.T) {
	h1 := HashPassword("same")
	h2 := HashPassword("same")
	if h1 == h2 {
		t.Fatal("expected different salts to produce different hashes")
	}
}