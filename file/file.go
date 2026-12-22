package file

import (
	"errors"
	"io"
	"io/fs"
	"maps"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/IzomSoftware/GinWrapper/logger"
	"github.com/gabriel-vasile/mimetype"
)

func GetFileExtension(filename string) string {
	str := strings.LastIndex(filename, ".")
	if str < 0 {
		return ""
	}
	return strings.ToLower(filename[str:])
}

func DetectMime(reader io.ReadSeeker) (string, error) {
	begin, err := reader.Seek(0, io.SeekCurrent)
	if err != nil {
		return "", err
	}

	defer reader.Seek(begin, io.SeekStart)

	if _, err := reader.Seek(0, io.SeekStart); err != nil {
		return "", err
	}

	mimetype, err := mimetype.DetectReader(reader)
	if err != nil {
		return "", err
	}

	return mimetype.String(), nil
}

func MergeSets(a map[string]struct{}, b map[string]struct{}) map[string]struct{} {
	out := make(map[string]struct{}, len(a)+len(b))
	maps.Copy(out, a)
	maps.Copy(out, b)
	return out
}

func ValidateURL(raw string, prefix string) string {
	if raw == "" || prefix == "" || !strings.HasPrefix(raw, "/") || !strings.HasPrefix(prefix, "/") || strings.Contains(raw, "\\") {
		return ""
	}
	uri, err := url.Parse(raw)
	if err != nil || uri.IsAbs() || uri.Host != "" || uri.Opaque != "" || uri.User != nil || uri.RawQuery != "" || uri.Fragment != "" || !strings.HasPrefix(uri.Path, "/") {
		return ""
	}
	cleaned := path.Clean(uri.Path)
	if !strings.HasPrefix(cleaned, prefix) {
		return ""
	}
	return cleaned
}

func isPathChar(c byte) bool {
	return (c >= 'a' && c <= 'z') ||
		(c >= 'A' && c <= 'Z') ||
		(c >= '0' && c <= '9') ||
		c == '.' || c == '_' || c == '-'
}

func ExtractPaths(text string, prefix string) []string {
	if !strings.HasPrefix(prefix, "/") {
		return nil
	}
	var seen map[string]struct{}
	var result []string
	for i := 0; i < len(text); {
		index := strings.Index(text[i:], prefix)
		if index < 0 {
			break
		}
		start := i + index
		end := start + len(prefix)
		for end < len(text) && isPathChar(text[end]) {
			end++
		}
		if end == start+len(prefix) {
			i = start + 1
			continue
		}
		if cleaned := ValidateURL(text[start:end], prefix); cleaned != "" {
			if _, exists := seen[cleaned]; !exists {
				if seen == nil {
					seen = make(map[string]struct{})
				}
				seen[cleaned] = struct{}{}
				result = append(result, cleaned)
			}
		}
		i = end
	}
	return result
}

func DeleteUnder(baseDir string, prefix string, rawURL string) {
	cleaned := ValidateURL(rawURL, prefix)
	if cleaned == "" {
		return
	}
	rel := strings.TrimPrefix(cleaned, prefix)
	if rel == "" {
		return
	}
	base := filepath.Clean(baseDir)
	filePath := filepath.Join(base, filepath.FromSlash(rel))
	if relPath, err := filepath.Rel(base, filePath); err != nil || !filepath.IsLocal(relPath) {
		return
	}
	info, err := os.Lstat(filePath)
	if err != nil {
		logger.Error("err", err)
		return
	}
	if info.IsDir() {
		logger.Error("file.go: FIle is a directory:", "path", filePath)
		return
	}
	if err := os.Remove(filePath); err != nil && !errors.Is(err, fs.ErrNotExist) {
		logger.Error("err", err)
	}
}

func SweepDir(dir string, urlPrefix string, referenced map[string]struct{}, cutoff time.Time, remove func(string)) int {
	deleted := 0
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			logger.Error("err", err)
			return nil
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return nil
		}
		urlPath := urlPrefix + filepath.ToSlash(rel)
		if _, inUse := referenced[urlPath]; inUse {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			logger.Error("err", err)
			return nil
		}
		if info.ModTime().After(cutoff) {
			return nil
		}
		remove(urlPath)
		deleted++
		return nil
	})
	if err != nil {
		logger.Error("err", err)
	}
	return deleted
}
