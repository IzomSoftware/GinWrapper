package parse

import (
	"fmt"
	"strings"
	"time"

	"github.com/IzomSoftware/GinWrapper/constants"
)

func ValidEmail(s string) bool {
	return constants.EmailRegex.MatchString(s)
}

func ValidUsername(s string) bool {
	return len(s) >= 3 && len(s) <= 30 && constants.UsernameRegex.MatchString(s)
}

func Slug(str string) string {
	str = constants.SlugReplacer.Replace(strings.ToLower(strings.TrimSpace(str)))
	for strings.Contains(str, "--") {
		str = strings.ReplaceAll(str, "--", "-")
	}
	return str
}

func Unique(base string, exists func(string) bool) string {
	str := base
	for attempt := 0; attempt < 3; attempt++ {
		if !exists(str) {
			return str
		}
		str = fmt.Sprintf("%s-%d", base, time.Now().UnixNano())
	}
	return str
}

func PrefixMatch(urlPath, prefix string) bool {
	if !strings.HasPrefix(urlPath, prefix) {
		return false
	}
	return len(urlPath) == len(prefix) || urlPath[len(prefix)] == '/'
}