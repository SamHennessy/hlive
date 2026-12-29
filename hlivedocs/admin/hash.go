package admin

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// HashFile is where the server looks for the password's hash, in the folder that it runs in. It mustn't be in assets, as
// anyone can read those.
const HashFile = "observer.hash"

const (
	// MinPasswordLength is the shortest password that's accepted, as anyone can try to guess it
	MinPasswordLength = 12

	hashName = "pbkdf2-sha256"
	// Each guess costs this much work, which is what OWASP recommends
	hashIterations    = 600_000
	maxHashIterations = 10_000_000
	saltSize          = 16
	hashParts         = 4
)

var (
	errShortPassword = fmt.Errorf("the password needs at least %d characters", MinPasswordLength)
	errBadHash       = errors.New("that isn't a password hash, make one with `make password`")
)

type passwordHash struct {
	iterations int
	salt, key  []byte
}

// Hash makes what's kept in HashFile. The password can't be read from it.
func Hash(password string) (string, error) {
	if len(password) < MinPasswordLength {
		return "", errShortPassword
	}

	return hash(password, hashIterations)
}

func hash(password string, iterations int) (string, error) {
	salt := make([]byte, saltSize)
	// It never returns an error
	_, _ = rand.Read(salt)

	key, err := pbkdf2.Key(sha256.New, password, salt, iterations, sha256.Size)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}

	encode := base64.RawStdEncoding.EncodeToString

	return strings.Join([]string{hashName, strconv.Itoa(iterations), encode(salt), encode(key)}, "$"), nil
}

func parseHash(s string) (passwordHash, error) {
	parts := strings.Split(strings.TrimSpace(s), "$")
	if len(parts) != hashParts || parts[0] != hashName {
		return passwordHash{}, errBadHash
	}

	iterations, errIterations := strconv.Atoi(parts[1])
	salt, errSalt := base64.RawStdEncoding.DecodeString(parts[2])
	key, errKey := base64.RawStdEncoding.DecodeString(parts[3])

	if errIterations != nil || errSalt != nil || errKey != nil ||
		iterations < 1 || iterations > maxHashIterations || len(salt) < saltSize || len(key) != sha256.Size {
		return passwordHash{}, errBadHash
	}

	return passwordHash{iterations: iterations, salt: salt, key: key}, nil
}

func (h passwordHash) matches(password string) bool {
	key, err := pbkdf2.Key(sha256.New, password, h.salt, h.iterations, sha256.Size)

	return err == nil && subtle.ConstantTimeCompare(key, h.key) == 1
}
