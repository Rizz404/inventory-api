package utils

import "golang.org/x/crypto/bcrypt"

// * Cost 12 keeps login around ~0.25s on one vCPU (14 took ~1s and made login an easy CPU DoS).
// * Existing cost-14 hashes still verify because bcrypt stores the cost in the hash.
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	return string(bytes), err
}

func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
