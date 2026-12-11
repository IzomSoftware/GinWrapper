package authentication

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
)

func GenerateOTP() (string, error) {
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
