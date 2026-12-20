package file

import (
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/IzomSoftware/GinWrapper/constants"
	"golang.org/x/net/html"
)

type htmlAttr struct {
	name string
	val  string
}

func hasControlChar(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] <= 0x1f || s[i] == 0x7f {
			return true
		}
	}
	return false
}

func hasUnsafeAttrChar(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < 0x20 && c != '\t' && c != '\n' && c != '\r') || c == 0x7f {
			return true
		}
	}
	return false
}

func isHiddenContainerTag(name string) bool {
	switch name {
	case "script", "style", "iframe", "object", "embed", "noscript", "noembed", "noframes", "xmp", "plaintext", "template", "svg", "math", "textarea", "title":
		return true
	}
	return false
}

func isPositiveIntUpTo(s string, maximum int) bool {
	if s == "" || len(s) > 10 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	v, err := strconv.Atoi(s)
	return err == nil && v >= 1 && v <= maximum
}

func sanitizeRel(val string, forceBlank bool) string {
	var parts [8]string
	n := 0
	hasNoopener := false
	hasNoreferrer := false

	for _, tok := range strings.Fields(val) {
		lower := strings.ToLower(tok)
		if !constants.AllowedRelValues[lower] {
			continue
		}
		dup := false
		for i := 0; i < n; i++ {
			if parts[i] == lower {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		if lower == "noopener" {
			hasNoopener = true
		} else if lower == "noreferrer" {
			hasNoreferrer = true
		}
		if n < len(parts) {
			parts[n] = lower
			n++
		}
	}

	if forceBlank {
		if !hasNoopener && n < len(parts) {
			parts[n] = "noopener"
			n++
		}
		if !hasNoreferrer && n < len(parts) {
			parts[n] = "noreferrer"
			n++
		}
	}

	if n == 0 {
		return ""
	}
	if n == 1 {
		return parts[0]
	}
	return strings.Join(parts[:n], " ")
}

func writeEscaped(b *strings.Builder, s string) {
	last := 0
	for i := 0; i < len(s); i++ {
		var esc string
		switch s[i] {
		case '&':
			esc = "&amp;"
		case '\'':
			esc = "&#39;"
		case '<':
			esc = "&lt;"
		case '>':
			esc = "&gt;"
		case '"':
			esc = "&#34;"
		default:
			continue
		}
		if last < i {
			b.WriteString(s[last:i])
		}
		b.WriteString(esc)
		last = i + 1
	}
	if last < len(s) {
		b.WriteString(s[last:])
	}
}

func writeEscapedBytes(b *strings.Builder, s []byte) {
	last := 0
	for i := 0; i < len(s); i++ {
		var esc string
		switch s[i] {
		case '&':
			esc = "&amp;"
		case '\'':
			esc = "&#39;"
		case '<':
			esc = "&lt;"
		case '>':
			esc = "&gt;"
		case '"':
			esc = "&#34;"
		default:
			continue
		}
		if last < i {
			b.Write(s[last:i])
		}
		b.WriteString(esc)
		last = i + 1
	}
	if last < len(s) {
		b.Write(s[last:])
	}
}

func IsSafeURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || len(trimmed) > constants.MaxURLBytes || hasControlChar(trimmed) || strings.ContainsRune(trimmed, '\\') {
		return ""
	}
	uri, err := url.Parse(trimmed)
	if err != nil || uri == nil {
		return ""
	}
	if uri.Scheme != "" && !constants.SafeAttrValueSchemes[uri.Scheme] {
		return ""
	}
	switch uri.Scheme {
	case "http", "https":
		if uri.Host == "" {
			return ""
		}
		return uri.String()
	case "mailto", "tel":
		if uri.Opaque == "" && uri.Path == "" {
			return ""
		}
		return uri.String()
	case "":
		if uri.Host == "" && uri.User == nil &&
			!strings.HasPrefix(trimmed, "//") &&
			(uri.Path == "" || (strings.HasPrefix(uri.Path, "/") && !strings.HasPrefix(uri.Path, "//"))) {
			return uri.String()
		}
	default:
		return uri.String()
	}
	return ""
}

func IsAttrValueSafe(attr string, val string) bool {
	switch attr {
	case "href":
		return IsSafeURL(val) != ""
	case "src", "poster", "background":
		trimmed := strings.TrimSpace(val)
		if trimmed == "" || len(trimmed) > constants.MaxURLBytes || hasControlChar(trimmed) || strings.ContainsRune(trimmed, '\\') {
			return false
		}
		uri, err := url.Parse(trimmed)
		if err != nil || uri == nil {
			return false
		}
		if uri.Scheme == "" {
			return uri.Host == "" && uri.User == nil &&
				!strings.HasPrefix(trimmed, "//") &&
				strings.HasPrefix(uri.Path, "/") && !strings.HasPrefix(uri.Path, "//")
		}
		if !constants.SafeImgSrcSchemes[uri.Scheme] {
			return false
		}
		if (uri.Scheme == "http" || uri.Scheme == "https") && uri.Host == "" {
			return false
		}
		return true
	case "action", "formaction", "cite", "data":
		return IsSafeURL(val) != ""
	case "ping":
		trimmed := strings.TrimSpace(val)
		if trimmed == "" || len(trimmed) > constants.MaxURLBytes {
			return false
		}
		for _, part := range strings.Fields(trimmed) {
			if IsSafeURL(part) == "" {
				return false
			}
		}
		return true
	case "width", "height":
		return isPositiveIntUpTo(strings.TrimSpace(val), constants.MaxImageDimension)
	case "target":
		return strings.EqualFold(strings.TrimSpace(val), "_blank")
	case "rel":
		return len(val) <= constants.MaxAttrValueBytes && !hasUnsafeAttrChar(val) && sanitizeRel(val, false) != ""
	default:
		return len(val) <= constants.MaxAttrValueBytes && !hasUnsafeAttrChar(val)
	}
}

func SanitizeHTML(raw string) string {
	if raw == "" {
		return ""
	}
	if !strings.ContainsAny(raw, "<>&'\"") {
		return raw
	}

	var strBuilder strings.Builder
	strBuilder.Grow(len(raw) + 64)

	htmlTokenizer := html.NewTokenizer(strings.NewReader(raw))
	universalAttrs := constants.AllowedAttrsPerTag["*"]
	var attrs []htmlAttr
	var openTagsBuf [16]string
	openTags := openTagsBuf[:0]
	skipTag := ""
	skipDepth := 0

	for {
		tokenizer := htmlTokenizer.Next()
		switch tokenizer {
		case html.ErrorToken:
			for i := len(openTags) - 1; i >= 0; i-- {
				strBuilder.WriteString("</")
				strBuilder.WriteString(openTags[i])
				strBuilder.WriteByte('>')
			}
			return strBuilder.String()
		case html.TextToken:
			if skipDepth > 0 {
				continue
			}
			writeEscapedBytes(&strBuilder, htmlTokenizer.Text())
		case html.StartTagToken, html.SelfClosingTagToken:
			nameBytes, hasAttr := htmlTokenizer.TagName()
			if skipDepth > 0 {
				if tokenizer == html.StartTagToken && string(nameBytes) == skipTag {
					skipDepth++
				}
				continue
			}
			if !constants.AllowedHTMLTags[string(nameBytes)] {
				if tokenizer == html.StartTagToken && isHiddenContainerTag(string(nameBytes)) {
					skipTag = string(nameBytes)
					skipDepth = 1
				}
				continue
			}
			name := string(nameBytes)
			isVoid := constants.VoidHTMLTags[name]
			if !isVoid && len(openTags) >= constants.MaxHTMLDepth {
				continue
			}

			strBuilder.WriteByte('<')
			strBuilder.WriteString(name)

			if hasAttr {
				attrs = attrs[:0]
				tagAttrs := constants.AllowedAttrsPerTag[name]
				hasTarget := false
				hasRel := false
				blank := false
				relRaw := ""

				for hasAttr {
					keyBytes, valBytes, more := htmlTokenizer.TagAttr()
					hasAttr = more
					key := string(keyBytes)
					if key == "style" || key == "srcset" || strings.HasPrefix(key, "on") {
						continue
					}
					if !universalAttrs[key] && !tagAttrs[key] {
						continue
					}
					if (key == "rel" && hasRel) || (key == "target" && hasTarget) {
						continue
					}
					seen := false
					for i := range attrs {
						if attrs[i].name == key {
							seen = true
							break
						}
					}
					if seen {
						continue
					}
					attrVal := string(valBytes)
					if !IsAttrValueSafe(key, attrVal) {
						continue
					}
					switch key {
					case "href", "src", "width", "height":
						attrVal = strings.TrimSpace(attrVal)
						attrs = append(attrs, htmlAttr{name: key, val: attrVal})
					case "target":
						hasTarget = true
						blank = true
						attrs = append(attrs, htmlAttr{name: key, val: "_blank"})
					case "rel":
						hasRel = true
						relRaw = attrVal
					default:
						attrs = append(attrs, htmlAttr{name: key, val: attrVal})
					}
				}

				if len(attrs) > 1 {
					sort.Slice(attrs, func(i, j int) bool {
						return attrs[i].name < attrs[j].name
					})
				}
				for i := range attrs {
					strBuilder.WriteByte(' ')
					strBuilder.WriteString(attrs[i].name)
					strBuilder.WriteString(`="`)
					writeEscaped(&strBuilder, attrs[i].val)
					strBuilder.WriteByte('"')
				}
				if rel := sanitizeRel(relRaw, blank); rel != "" {
					strBuilder.WriteString(` rel="`)
					writeEscaped(&strBuilder, rel)
					strBuilder.WriteByte('"')
				}
			}

			if isVoid {
				if tokenizer == html.SelfClosingTagToken {
					strBuilder.WriteString(" />")
				} else {
					strBuilder.WriteByte('>')
				}
			} else {
				strBuilder.WriteByte('>')
				openTags = append(openTags, name)
			}
		case html.EndTagToken:
			tagName, _ := htmlTokenizer.TagName()
			if skipDepth > 0 {
				if string(tagName) == skipTag {
					skipDepth--
					if skipDepth == 0 {
						skipTag = ""
					}
				}
				continue
			}
			if !constants.AllowedHTMLTags[string(tagName)] || constants.VoidHTMLTags[string(tagName)] {
				continue
			}
			name := string(tagName)
			idx := -1
			for i := len(openTags) - 1; i >= 0; i-- {
				if openTags[i] == name {
					idx = i
					break
				}
			}
			if idx < 0 {
				continue
			}
			for i := len(openTags) - 1; i >= idx; i-- {
				strBuilder.WriteString("</")
				strBuilder.WriteString(openTags[i])
				strBuilder.WriteByte('>')
			}
			openTags = openTags[:idx]
		}
	}
}
