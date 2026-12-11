package authentication

import (
	"golang.org/x/crypto/bcrypt"
)

type HashManager struct {
	HashCost int
}

func NewHashManager(hashCost int) HashManager {
	return HashManager{
		HashCost: hashCost,
	}
}

func (H *HashManager) GenerateHash(input string) (string, error) {
	cost := H.HashCost
	if cost == 0 {
		cost = bcrypt.MinCost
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
