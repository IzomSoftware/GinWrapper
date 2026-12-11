package authentication

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"strconv"
	"time"

	"github.com/IzomSoftware/GinWrapper/storage/redis"
	"golang.org/x/crypto/bcrypt"
)

var ErrOtpNotFound = fmt.Errorf("Otp not found")
var ErrOtpRateLimited = fmt.Errorf("Rate limited")
var ErrOtpBadCode = fmt.Errorf("Bad otp code")

type OTPManager struct {
	redis       *redis.Storage
	TTL         time.Duration
	MaxAttempts int
	HashCost    int
}

func NewOTPManager(redis *redis.Storage, ttl time.Duration, maxAttempts int, hashCost int) *OTPManager {
	return &OTPManager{
		redis:       redis,
		TTL:         ttl,
		MaxAttempts: maxAttempts,
		HashCost:    hashCost,
	}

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

func (O *OTPManager) Issue(target string) (string, string, time.Duration, error) {
	code, err := O.GenerateOTP()
	if err != nil {
		return "", "", 0, err
	}
	cost := O.HashCost
	if cost == 0 {
		cost = bcrypt.MinCost
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(code), cost)
	if err != nil {
		return "", "", 0, err
	}
	ttl := O.TTL
	if ttl <= 0 {
		ttl = 2 * time.Minute
	}
	key := fmt.Sprintf("otp:%s", target)
	if err = O.redis.Set(key, string(hashed), ttl); err != nil {
		return "", "", 0, err
	}
	O.redis.Del(fmt.Sprintf("otp:attempts:%s", target))
	return code, string(hashed), ttl, nil
}

func (O *OTPManager) Exhausted(target string) bool {
	attemptsStr, err := O.redis.Get(fmt.Sprintf("otp:attempts:%s", target))
	if err != nil {
		return false
	}
	attempts, err := strconv.Atoi(attemptsStr)
	return err == nil && attempts >= O.MaxAttempts
}

func (O *OTPManager) Verify(target, code string) error {
	otpKey := fmt.Sprintf("otp:%s", target)
	otpAttemptsKey := fmt.Sprintf("otp:attempts:%s", target)

	hashed, err := O.redis.Get(otpKey)
	if err != nil || hashed == "" {
		return ErrOtpNotFound
	}

	attemptsStr, err := O.redis.Get(otpAttemptsKey)
	attempts, _ := strconv.Atoi(attemptsStr)
	if err == nil && attempts >= O.MaxAttempts {
		return ErrOtpRateLimited
	}

	if bcrypt.CompareHashAndPassword([]byte(hashed), []byte(code)) != nil {
		ttl := O.TTL
		if ttl <= 0 {
			ttl = 2 * time.Minute
		}
		O.redis.Set(otpAttemptsKey, strconv.Itoa(attempts+1), ttl)
		return ErrOtpBadCode
	}

	O.redis.Del(otpKey)
	O.redis.Del(otpAttemptsKey)
	return nil
}
