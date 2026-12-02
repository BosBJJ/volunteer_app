package auth

import (
	"fmt"

	"github.com/alexedwards/argon2id"
)

var DefaultParams = &argon2id.Params{
	Memory:      64 * 1024,
	Iterations:  3,
	Parallelism: 4,
	SaltLength:  16,
	KeyLength:   32,
}

func HashPassword(password string) (string, error) {
	hash, err := argon2id.CreateHash(password, DefaultParams)
	if err != nil {
		return "", fmt.Errorf("Could not hash password: %w", err)
	}
	return hash, nil
}

func VerifyPassword(password, hash string) (bool, error) {
	isSame, err := argon2id.ComparePasswordAndHash(password, hash)
	if err != nil {
		return false, fmt.Errorf("Unable to compare password and hash: %w", err)
	}
	return isSame, nil
}
