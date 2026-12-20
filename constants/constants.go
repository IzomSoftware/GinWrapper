package constants

import "fmt"

const (
	MaxURLBytes       = 4096
	MaxAttrValueBytes = 4096
	MaxImageDimension = 8192
	MaxHTMLDepth      = 128
)

var AllowedHTMLTags = map[string]bool{
	"p": true, "br": true, "hr": true, "strong": true, "em": true, "u": true,
	"s": true, "ul": true, "ol": true, "li": true,
	"h2": true, "h3": true, "h4": true, "h5": true, "h6": true,
	"blockquote": true, "code": true, "pre": true,
	"figure": true, "figcaption": true,
	"table": true, "thead": true, "tbody": true, "tr": true, "th": true, "td": true,
	"span": true, "div": true, "a": true, "img": true,
}

var VoidHTMLTags = map[string]bool{
	"br": true, "hr": true, "img": true,
}

var AllowedAttrsPerTag = map[string]map[string]bool{
	"a":   {"href": true, "title": true, "target": true, "rel": true},
	"img": {"src": true, "alt": true, "title": true, "width": true, "height": true},
	"*":   {"class": true},
}

var SafeAttrValueSchemes = map[string]bool{
	"http": true, "https": true, "mailto": true, "tel": true,
}

var SafeImgSrcSchemes = map[string]bool{
	"http": true, "https": true,
}

var AllowedRelValues = map[string]bool{
	"noopener": true, "noreferrer": true, "nofollow": true, "ugc": true, "sponsored": true,
}

var ErrInvalidToken = fmt.Errorf("Invalid token")
var ErrInvalidSigning = fmt.Errorf("Invalid signing method")
var ErrInvalidTokenType = fmt.Errorf("Invalid token type")
var ErrRevoked = fmt.Errorf("Token has been revoked")
var ErrOtpNotFound = fmt.Errorf("Otp not found")
var ErrOtpRateLimited = fmt.Errorf("Rate limited")
var ErrOtpBadCode = fmt.Errorf("Bad otp code")
var ErrNoStorageEnabled = fmt.Errorf("no storage backend enabled")
var ErrMultipleStorageSources = fmt.Errorf("cannot enable multiple Redis/SQL databases at once")
