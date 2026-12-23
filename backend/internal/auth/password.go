// Package auth hashes passwords and issues the JWTs members sign in with.
package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/bcrypt"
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

func derive(password string, salt []byte, time, memory uint32, threads uint8, length int) []byte {
	hashing <- struct{}{}
	defer func() { <-hashing }()
	return argon2.IDKey([]byte(password), salt, time, memory, threads, uint32(length))
}

var b64 = base64.RawStdEncoding

var prefix = fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$", argon2.Version, memoryKiB, passes, threads)

// HashPassword returns the hash to store in members.password_hash.
func HashPassword(password string) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	return prefix + b64.EncodeToString(salt) + "$" + b64.EncodeToString(derive(password, salt, passes, memoryKiB, threads, keyLen)), nil
}

// maxMemoryKiB keeps a stored hash from asking for more than the Droplet has.
const maxMemoryKiB = 128 * 1024

// CheckPassword reports whether password matches hash, which is argon2id or
// bcrypt, as members.password_hash allows. The first host is added by hand, so
// the cost may differ from HashPassword's.
func CheckPassword(hash, password string) bool {
	if strings.HasPrefix(hash, "$2") {
		return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
	}
	// $argon2id$v=19$m=19456,t=2,p=1$salt$key
	part := strings.Split(hash, "$")
	if len(part) != 6 || part[1] != "argon2id" || part[2] != fmt.Sprintf("v=%d", argon2.Version) {
		return false
	}
	var memory, time uint32
	var lanes uint8
	if _, err := fmt.Sscanf(part[3], "m=%d,t=%d,p=%d", &memory, &time, &lanes); err != nil {
		return false
	}
	if memory > maxMemoryKiB || time < 1 || time > 10 || lanes < 1 {
		return false
	}
	salt, err := b64.DecodeString(part[4])
	if err != nil {
		return false
	}
	key, err := b64.DecodeString(part[5])
	if err != nil || len(key) < 16 {
		return false
	}
	return subtle.ConstantTimeCompare(key, derive(password, salt, time, memory, lanes, len(key))) == 1
}
