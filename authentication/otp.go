package authentication

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"time"

	"github.com/IzomSoftware/GinWrapper/storage/redis"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type OTPManager struct {
	redis 		*redis.Storage
	TTL         time.Duration
	MaxAttempts int
	HashCost    int
}

func (O *OTPManager) GenerateOTP() (string, error) {
	buff := make([]byte, 4)
	for {
		if _, err := rand.Read(buff); err != nil {
			return "", err
		}
		n := binary.BigEndian.Uint32(buff)
		if n < 4294963200 {
			return fmt.Sprintf("%06d", n%1000000), nil
		}
	}
}

func (O *OTPManager) Issue(c *gin.Context, target string) (string, string, time.Duration, error) {
	code, err := O.GenerateOTP()
	if err != nil {
		return "", "", 0, err
	}
	if O.HashCost == 0 {
		O.HashCost = bcrypt.MinCost
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(code), O.HashCost)
	if err != nil {
		return "", "", 0, err
	}
	if O.TTL <= 0 {
		O.TTL = 2*time.Minute
	}
	key := fmt.Sprintf("otp:%s", target)
	if err = O.redis.Set(key, string(hashed), O.TTL); err != nil {
		return "", "", 0, err
	}
	return code, string(hashed), O.TTL, nil
}