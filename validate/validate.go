package validate

import "github.com/IzomSoftware/GinWrapper/constants"

func ValidEmail(s string) bool {
	return constants.EmailRegex.MatchString(s)
}

func ValidUsername(s string) bool {
	return len(s) >= 3 && len(s) <= 30 && constants.UsernameRegex.MatchString(s)
}