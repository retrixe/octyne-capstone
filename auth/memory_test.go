package auth

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeUsersJSON(t *testing.T, hash string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "users.json")
	err := os.WriteFile(path, []byte(`{"testuser":"`+hash+`"}`), 0644)
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func TestMemoryAuthenticatorLoginValidateLogout(t *testing.T) {
	hash := HashPassword("goodpass")
	path := writeUsersJSON(t, hash)
	auth, err := NewMemoryAuthenticator(path)
	if err != nil {
		t.Fatal(err)
	}
	defer auth.Close()
	deadline := time.Now().Add(2 * time.Second)
	for {
		token, err := auth.Login("testuser", "goodpass")
		if token != "" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for users.json to load")
		}
		time.Sleep(10 * time.Millisecond)
		_ = err
	}

	token, err := auth.Login("testuser", "goodpass")
	if err != nil || token == "" {
		t.Fatalf("expected login success, got token=%q err=%v", token, err)
	}
	bad, err := auth.Login("testuser", "wrong")
	if err != nil {
		t.Fatal(err)
	}
	if bad != "" {
		t.Fatal("expected failed login to return empty token")
	}
	req := fakeRequest(token)
	user, err := auth.Validate(req)
	if err != nil || user != "testuser" {
		t.Fatalf("Validate: got %q err=%v", user, err)
	}
	ok, err := auth.Logout(token)
	if err != nil || !ok {
		t.Fatalf("Logout: ok=%v err=%v", ok, err)
	}
	user, _ = auth.Validate(req)
	if user != "" {
		t.Fatal("token should be invalid after logout")
	}
}