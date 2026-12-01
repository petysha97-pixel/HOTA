package service

import (
	"HOTA/internal/models"
	"HOTA/internal/repositories"
	"database/sql"
	"github.com/golang-jwt/jwt/v5"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// Тесты используют отдельную временную БД.
func sessionTestDB(t *testing.T) *sql.DB {
	t.Helper()
	t.Setenv("SECRET_JWT", "test-only-session-secret-at-least-32-bytes")
	db, err := sql.Open("sqlite", filepath.ToSlash(filepath.Join(t.TempDir(), "sessions.db"))+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		t.Fatal(err)
	}
	old := models.UserDB
	models.UserDB = db
	t.Cleanup(func() { models.UserDB = old; db.Close() })
	if _, err := db.Exec("CREATE TABLE users(id INTEGER PRIMARY KEY, Password TEXT NOT NULL)"); err != nil {
		t.Fatal(err)
	}
	hash, err := Hash_password("OldPass1!")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO users VALUES(1,?),(2,?)", hash, hash); err != nil {
		t.Fatal(err)
	}
	if err := repositories.EnsureTokenVersion(db); err != nil {
		t.Fatal(err)
	}
	return db
}
func TestSessionPasswordRevokesAllOldTokens(t *testing.T) {
	db := sessionTestDB(t)
	first, err := CreatJWT(1)
	if err != nil {
		t.Fatal(err)
	}
	second, err := CreatJWT(1)
	if err != nil {
		t.Fatal(err)
	}
	other, err := CreatJWT(2)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := db.QueryRow("SELECT Password FROM users WHERE id=1").Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if err := ValidateUpdatePass(1, "wrong", "NewPass2!"); err == nil {
		t.Fatal("wrong password accepted")
	}
	if err := ValidateUpdatePass(1, "OldPass1!", "OldPass1!"); err == nil {
		t.Fatal("identical password accepted")
	}
	if _, err := ValidateToken(first.Token); err != nil {
		t.Fatal("failed change revoked session")
	}
	if err := ValidateUpdatePass(1, "OldPass1!", "NewPass2!"); err != nil {
		t.Fatal(err)
	}
	for _, token := range []string{first.Token, second.Token} {
		if _, err := ValidateToken(token); err == nil {
			t.Fatal("old token accepted")
		}
	}
	if _, err := ValidateToken(other.Token); err != nil {
		t.Fatal("other account logged out")
	}
	if _, err := CreatJWTForPassword(1, hash); err == nil {
		t.Fatal("stale login hash accepted")
	}
	var newHash string
	if err := db.QueryRow("SELECT Password FROM users WHERE id=1").Scan(&newHash); err != nil {
		t.Fatal(err)
	}
	fresh, err := CreatJWTForPassword(1, newHash)
	if err != nil {
		t.Fatal(err)
	}
	if id, err := ValidateToken(fresh.Token); err != nil || id != "1" {
		t.Fatalf("new login failed: %s %v", id, err)
	}
	if err := repositories.EnsureTokenVersion(db); err != nil {
		t.Fatal(err)
	}
	var version int
	if err := db.QueryRow("SELECT token_version FROM users WHERE id=1").Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != 2 {
		t.Fatalf("migration reset version: %d", version)
	}
	if _, err := db.Exec("DELETE FROM users WHERE id=1"); err != nil {
		t.Fatal(err)
	}
	if _, err := ValidateToken(fresh.Token); err == nil {
		t.Fatal("deleted user token accepted")
	}
}
func TestSessionRejectsInvalidClaims(t *testing.T) {
	sessionTestDB(t)
	good := jwt.RegisteredClaims{Subject: "1", Issuer: "balance", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}
	for _, name := range []string{"legacy", "expired", "no_exp", "issuer", "bad_id", "version", "algorithm", "signature"} {
		t.Run(name, func(t *testing.T) {
			claims := sessionClaims{TokenVersion: 1, RegisteredClaims: good}
			method := jwt.SigningMethod(jwt.SigningMethodHS256)
			secret := []byte("test-only-session-secret-at-least-32-bytes")
			switch name {
			case "legacy":
				claims.TokenVersion = 0
			case "expired":
				claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Hour))
			case "no_exp":
				claims.ExpiresAt = nil
			case "issuer":
				claims.Issuer = "other"
			case "bad_id":
				claims.Subject = "-1"
			case "version":
				claims.TokenVersion = 2
			case "algorithm":
				method = jwt.SigningMethodHS384
			case "signature":
				secret = []byte("wrong")
			}
			token, err := jwt.NewWithClaims(method, claims).SignedString(secret)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := ValidateToken(token); err == nil {
				t.Fatal("invalid token accepted")
			}
		})
	}
}
func TestSessionConcurrentPasswordChange(t *testing.T) {
	db := sessionTestDB(t)
	var group sync.WaitGroup
	start := make(chan struct{})
	results := make(chan error, 2)
	for _, password := range []string{"NewPass2!", "OtherPass3!"} {
		group.Add(1)
		go func(p string) { defer group.Done(); <-start; results <- ValidateUpdatePass(1, "OldPass1!", p) }(password)
	}
	close(start)
	group.Wait()
	close(results)
	successes := 0
	for err := range results {
		if err == nil {
			successes++
		}
	}
	var version int
	if err := db.QueryRow("SELECT token_version FROM users WHERE id=1").Scan(&version); err != nil {
		t.Fatal(err)
	}
	if successes != 1 || version != 2 {
		t.Fatalf("successes=%d version=%d", successes, version)
	}
}
