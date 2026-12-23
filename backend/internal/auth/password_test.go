package auth

import (
	"testing"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/bcrypt"
)

func TestCheckPassword(t *testing.T) {
	own, err := HashPassword("secret-word")
	if err != nil {
		t.Fatal(err)
	}
	salt := []byte("0123456789abcdef")
	// Other costs, as a hand-run script might use.
	other := "$argon2id$v=19$m=65536,t=3,p=4$" + b64.EncodeToString(salt) + "$" +
		b64.EncodeToString(argon2.IDKey([]byte("secret-word"), salt, 3, 65536, 4, 32))
	bc, err := bcrypt.GenerateFromPassword([]byte("secret-word"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	for _, hash := range []string{own, other, string(bc)} {
		if !CheckPassword(hash, "secret-word") || CheckPassword(hash, "wrong-word") {
			t.Errorf("wrong result for %.30s", hash)
		}
	}
	for _, hash := range []string{"", "secret-word", "$argon2id$v=19$m=4000000,t=1,p=1$c2FsdHNhbHQ$a2V5a2V5a2V5a2V5a2V5a2V5"} {
		if CheckPassword(hash, "secret-word") {
			t.Errorf("accepted %q", hash)
		}
	}
}
