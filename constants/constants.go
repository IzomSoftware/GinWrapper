package constants

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

const (
	PostgreSQLDriverName   = "pgx"
	AcceptEncodingHeader   = "Accept-Encoding"
	MaxURLBytes            = 4096
	MaxAttrValueBytes      = 4096
	MaxImageDimension      = 8192
	MaxHTMLDepth           = 128
	DefaultSitemapCacheTTL = 10 * time.Minute
)

var (
	AllowedHTMLTags = map[string]bool{
		"p": true, "br": true, "hr": true, "strong": true, "em": true, "u": true,
		"s": true, "ul": true, "ol": true, "li": true,
		"h2": true, "h3": true, "h4": true, "h5": true, "h6": true,
		"blockquote": true, "code": true, "pre": true,
		"figure": true, "figcaption": true,
		"table": true, "thead": true, "tbody": true, "tr": true, "th": true, "td": true,
		"span": true, "div": true, "a": true, "img": true,
	}
	VoidHTMLTags = map[string]bool{
		"br": true, "hr": true, "img": true,
	}
	AllowedAttrsPerTag = map[string]map[string]bool{
		"a":   {"href": true, "title": true, "target": true, "rel": true},
		"img": {"src": true, "alt": true, "title": true, "width": true, "height": true},
		"*":   {"class": true},
	}
	SafeAttrValueSchemes = map[string]bool{
		"http": true, "https": true, "mailto": true, "tel": true,
	}
	SafeImgSrcSchemes = map[string]bool{
		"http": true, "https": true,
	}
	AllowedRelValues = map[string]bool{
		"noopener": true, "noreferrer": true, "nofollow": true, "ugc": true, "sponsored": true,
	}
	UncompressedExtensions = map[string]struct{}{
		".jpg": {}, ".jpeg": {}, ".png": {}, ".gif": {}, ".webp": {}, ".avif": {}, ".ico": {},
		".woff": {}, ".woff2": {}, ".ttf": {}, ".otf": {}, ".eot": {},
		".mp4": {}, ".webm": {}, ".ogg": {}, ".mp3": {}, ".wav": {}, ".mov": {}, ".m4v": {}, ".m4a": {},
		".zip": {}, ".7z": {}, ".gz": {}, ".br": {}, ".pdf": {},
	}
)

var (
	ApiNotFoundBody           = []byte(`{"error":"not_found"}`)
	ErrInvalidToken           = fmt.Errorf("Invalid token")
	ErrInvalidSigning         = fmt.Errorf("Invalid signing method")
	ErrInvalidTokenType       = fmt.Errorf("Invalid token type")
	ErrEmptyJWTSecret         = fmt.Errorf("Empty JWT secret")
	ErrRevoked                = fmt.Errorf("Token has been revoked")
	ErrOtpNotFound            = fmt.Errorf("Otp not found")
	ErrOtpRateLimited         = fmt.Errorf("Rate limited")
	ErrOtpBadCode             = fmt.Errorf("Bad otp code")
	ErrNoStorageEnabled       = fmt.Errorf("no storage backend enabled")
	ErrMultipleStorageSources = fmt.Errorf("cannot enable multiple Redis/SQL databases at once")
	ErrInvalidHandlerNil      = fmt.Errorf("Invalid handler is nil")
	ErrUniqueGenerationFailed = fmt.Errorf("Unique generation failed")
	EmailRegex                = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	UsernameRegex             = regexp.MustCompile(`^[a-zA-Z0-9_.\-]+$`)
	SlugReplacer              = strings.NewReplacer(
		" ", "-", "/", "-",
		"\u060c", "", ":", "", "?", "", "\"", "", "'", "",
	)
)
