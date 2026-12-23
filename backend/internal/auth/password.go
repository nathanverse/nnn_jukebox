// Package auth hashes passwords and issues the JWTs members sign in with.
package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// argon2id cost: 19 MiB a hash, small enough for the 512 MB Droplet.
const (
	memoryKiB = 19 * 1024
	passes    = 2
	threads   = 1
	keyLen    = 32
	saltLen   = 16
)

// hashing limits how many hashes hold their memory at once.
var hashing = make(chan struct{}, 2)

func derive(password string, salt []byte) []byte {
	hashing <- struct{}{}
	defer func() { <-hashing }()
	return argon2.IDKey([]byte(password), salt, passes, memoryKiB, threads, keyLen)
}

var b64 = base64.RawStdEncoding

var prefix = fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$", argon2.Version, memoryKiB, passes, threads)

// HashPassword returns the hash to store in members.password_hash.
func HashPassword(password string) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	return prefix + b64.EncodeToString(salt) + "$" + b64.EncodeToString(derive(password, salt)), nil
}

// CheckPassword reports whether password matches hash. It only reads hashes
// with the current parameters; changing them needs a fallback here.
func CheckPassword(hash, password string) bool {
	rest, ok := strings.CutPrefix(hash, prefix)
	if !ok {
		return false
	}
	saltText, keyText, ok := strings.Cut(rest, "$")
	if !ok {
		return false
	}
	salt, err := b64.DecodeString(saltText)
	if err != nil {
		return false
	}
	key, err := b64.DecodeString(keyText)
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(key, derive(password, salt)) == 1
}
