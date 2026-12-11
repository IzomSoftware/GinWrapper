package authentication

import (
	"github.com/google/uuid"

	"golang.org/x/crypto/bcrypt"
)

type HashManager struct {
	HashCost    int
}

func (H *HashManager) GenerateHash(input string) (string, error) {
	if H.HashCost == 0 {
		H.HashCost = bcrypt.MinCost
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input), H.HashCost)
	if err != nil {
		return "", err
	}

	return string(hash), nil
}

func (H *HashManager) ValidateHash(hash string, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

func GenerateUUID() string {
	return uuid.New().String()
}
