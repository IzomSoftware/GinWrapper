package static

import (
	"bytes"
	"database/sql"
	"encoding/xml"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/IzomSoftware/GinWrapper/cidr"
	"github.com/IzomSoftware/GinWrapper/configuration"
	"github.com/IzomSoftware/GinWrapper/constants"
	"github.com/IzomSoftware/GinWrapper/logger"
	"github.com/IzomSoftware/GinWrapper/parse"
	"github.com/IzomSoftware/GinWrapper/response"
	"github.com/IzomSoftware/GinWrapper/storage"
	"github.com/gin-gonic/gin"
	"golang.org/x/sync/singleflight"
)

type SitemapURL struct {
	Path       string
	LastMod    string
	ChangeFreq string
	Priority   string
}

type SitemapQuery struct {
	Query      string
	Prefix     string
	ChangeFreq string
	Priority   string
}

type StaticManager struct {
	RootCache               sync.Map
	SiteBaseURL             string
	SPABuildRoot            string
	SPAIndexFile            string
	APIPrefix               string
	BanDuration             time.Duration
	ImmutablePrefixes       []string
	DeniedPrefixes          []string
	ImmutableCacheControl   string
	DefaultCacheControl     string
	SitemapRoute            string
	SitemapHTTPCacheControl string
	SitemapCacheTTL         time.Duration
	SitemapStaticPages      []SitemapURL
	SitemapQueries          []SitemapQuery

	osRoots      sync.Map
	sitemapCache atomic.Pointer[cachedSitemap]
	sitemapGroup singleflight.Group
	lastByteLen  atomic.Int64
}

type cachedSitemap struct {
	bytes  []byte
	expiry time.Time
}

func (S *StaticManager) resolveRoot(root string) string {
	if val, ok := S.RootCache.Load(root); ok {
		return val.(string)
	}
	absolute, err := filepath.Abs(root)
	if err != nil {
		return ""
	}
	if resolved, err := filepath.EvalSymlinks(absolute); err == nil {
		absolute = resolved
	}
	S.RootCache.Store(root, absolute)
	return absolute
}

func (S *StaticManager) openRoot(root string) *os.Root {
	if val, ok := S.osRoots.Load(root); ok {
		return val.(*os.Root)
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil
	}
	actual, loaded := S.osRoots.LoadOrStore(root, r)
	if loaded {
		r.Close()
		return actual.(*os.Root)
	}
	return r
}

func (S *StaticManager) GetSPARoot() string {
	return S.resolveRoot(S.SPABuildRoot)
}

func parseAcceptEncodings(header string) (wantBr, wantGzip bool) {
	var seenBr, seenGzip bool
	for part := range strings.SplitSeq(header, ",") {
		if seenBr && seenGzip {
			break
		}
		name, params, _ := strings.Cut(part, ";")
		name = strings.TrimSpace(name)

		isBr := !seenBr && strings.EqualFold(name, "br")
		isGzip := !seenGzip && strings.EqualFold(name, "gzip")
		if !isBr && !isGzip {
			continue
		}

		q := 1.0
		for p := range strings.SplitSeq(params, ";") {
			p = strings.TrimSpace(p)
			if len(p) >= 2 && (p[0] == 'q' || p[0] == 'Q') && p[1] == '=' {
				if v, err := strconv.ParseFloat(p[2:], 64); err == nil {
					q = v
				}
			}
		}

		if isBr {
			seenBr = true
			wantBr = q > 0
		} else {
			seenGzip = true
			wantGzip = q > 0
		}
	}
	return wantBr, wantGzip
}

func (S *StaticManager) cachePolicy(urlPath string) string {
	for _, prefix := range S.ImmutablePrefixes {
		if parse.PrefixMatch(urlPath, prefix) {
			return S.ImmutableCacheControl
		}
	}
	return S.DefaultCacheControl
}

func hasVaryAcceptEncoding(h http.Header) bool {
	for _, v := range h["Vary"] {
		for part := range strings.SplitSeq(v, ",") {
			if strings.EqualFold(strings.TrimSpace(part), constants.AcceptEncodingHeader) {
				return true
			}
		}
	}
	return false
}

func tryServeCompressed(c *gin.Context, header http.Header, baseName string, suffix string, encoding string, mimeType string, open func(suffix string) (*os.File, error)) bool {
	file, err := open(suffix)
	if err != nil {
		return false
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil || info.IsDir() {
		return false
	}
	header.Set("Content-Encoding", encoding)
	header.Set("Content-Type", mimeType)
	http.ServeContent(c.Writer, c.Request, baseName, info.ModTime(), file)
	return true
}

func serveOpened(c *gin.Context, baseName, cacheControl string, open func(suffix string) (*os.File, error)) bool {
	headerWriter := c.Writer.Header()
	headerWriter.Set("Cache-Control", cacheControl)

	if ext := strings.ToLower(filepath.Ext(baseName)); ext != "" {
		if _, skip := constants.UncompressedExtensions[ext]; !skip {
			if !hasVaryAcceptEncoding(headerWriter) {
				headerWriter.Add("Vary", constants.AcceptEncodingHeader)
			}
			if accept := c.Request.Header.Get(constants.AcceptEncodingHeader); accept != "" {
				wantBr, wantGzip := parseAcceptEncodings(accept)
				if wantBr || wantGzip {
					if mt := mime.TypeByExtension(ext); mt != "" {
						if !strings.Contains(mt, "charset") && strings.HasPrefix(mt, "text/") {
							mt += "; charset=utf-8"
						}
						if wantBr && tryServeCompressed(c, headerWriter, baseName, ".br", "br", mt, open) {
							return true
						}
						if wantGzip && tryServeCompressed(c, headerWriter, baseName, ".gz", "gzip", mt, open) {
							return true
						}
					}
				}
			}
		}
	}

	file, err := open("")
	if err != nil {
		return false
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil || info.IsDir() {
		return false
	}
	http.ServeContent(c.Writer, c.Request, baseName, info.ModTime(), file)
	return true
}

func (S *StaticManager) serveFromRoot(c *gin.Context, root *os.Root, relPath, cacheControl string) bool {
	if relPath == "" || relPath == "/" {
		return false
	}
	rel := strings.TrimPrefix(filepath.Clean("/"+relPath), string(filepath.Separator))
	if rel == "" || rel == "." || !filepath.IsLocal(rel) {
		return false
	}

	return serveOpened(c, filepath.Base(rel), cacheControl, func(suffix string) (*os.File, error) {
		return root.Open(rel + suffix)
	})
}

func (S *StaticManager) ServeStaticFileOptimized(c *gin.Context, filePath, cacheControl string) {
	if !serveOpened(c, filepath.Base(filePath), cacheControl, func(suffix string) (*os.File, error) {
		return os.Open(filePath + suffix)
	}) {
		c.Status(http.StatusNotFound)
	}
}

func (S *StaticManager) ServeDir(c *gin.Context, root, cacheControl string) bool {
	relPath := c.Param("filepath")
	if len(S.DeniedPrefixes) > 0 {
		for _, prefix := range S.DeniedPrefixes {
			if parse.PrefixMatch(filepath.Clean("/"+relPath), prefix) {
				return false
			}
		}
	}
	rootDir := S.openRoot(root)
	if rootDir == nil {
		return false
	}
	return S.serveFromRoot(c, rootDir, relPath, cacheControl)
}

func (S *StaticManager) InvalidResponse(c *gin.Context, storageRef *storage.Storage, cfg *configuration.Config) {
	if storageRef.Redis != nil {
		ip := cidr.GetIP(c, cfg.ReverseProxyMode)
		if err := response.BanIP(storageRef.Redis, ip, S.BanDuration); err != nil {
			logger.Error("err", err)
		}
	}
	response.AbortForbidden(c, cfg.ReverseProxyMode)
}

func (S *StaticManager) ServeSPA(c *gin.Context) {
	if method := c.Request.Method; method != http.MethodGet && method != http.MethodHead {
		c.Header("Allow", "GET, HEAD")
		c.Status(http.StatusMethodNotAllowed)
		return
	}

	p := c.Request.URL.Path
	if parse.PrefixMatch(p, S.APIPrefix) {
		c.Data(http.StatusNotFound, "application/json; charset=utf-8", constants.ApiNotFoundBody)
		return
	}

	r := S.openRoot(S.SPABuildRoot)
	if r == nil {
		c.Status(http.StatusNotFound)
		return
	}

	if p != "/" && S.serveFromRoot(c, r, p, S.cachePolicy(p)) {
		return
	}

	if !S.serveFromRoot(c, r, S.SPAIndexFile, S.cachePolicy(S.SPAIndexFile)) {
		c.Status(http.StatusNotFound)
	}
}

func (S *StaticManager) RegisterSitemapRoute(engine *gin.Engine, storageRef *storage.Storage) {
	handler := func(c *gin.Context) {
		xmlBytes := S.getOrBuildSitemap(storageRef)
		c.Header("Cache-Control", S.SitemapHTTPCacheControl)
		c.Data(http.StatusOK, "application/xml; charset=utf-8", xmlBytes)
	}
	engine.GET(S.SitemapRoute, handler)
	engine.HEAD(S.SitemapRoute, handler)
}

func (S *StaticManager) Build(storageRef *storage.Storage) string {
	return string(S.getOrBuildSitemap(storageRef))
}

func (S *StaticManager) getOrBuildSitemap(storageRef *storage.Storage) []byte {
	if S.SitemapCacheTTL > 0 {
		if cached := S.sitemapCache.Load(); cached != nil && time.Now().Before(cached.expiry) {
			return cached.bytes
		}

		v, _, _ := S.sitemapGroup.Do("sitemap", func() (any, error) {
			if cached := S.sitemapCache.Load(); cached != nil && time.Now().Before(cached.expiry) {
				return cached, nil
			}
			xmlBytes, allOK := S.buildSitemapUncached(storageRef)
			res := &cachedSitemap{bytes: xmlBytes}
			if allOK {
				res.expiry = time.Now().Add(S.SitemapCacheTTL)
				S.sitemapCache.Store(res)
			}
			return res, nil
		})
		return v.(*cachedSitemap).bytes
	}

	xmlBytes, _ := S.buildSitemapUncached(storageRef)
	return xmlBytes
}

func (S *StaticManager) buildSitemapUncached(storageRef *storage.Storage) ([]byte, bool) {
	var buf bytes.Buffer
	var scratch bytes.Buffer
	buf.Grow(max(int(S.lastByteLen.Load()), len(S.SitemapStaticPages)*128+512))
	scratch.Grow(128)

	baseURL := strings.TrimRight(S.SiteBaseURL, "/")
	buf.WriteString(xml.Header)
	buf.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)

	hasURLs := false
	for i := range S.SitemapStaticPages {
		writeSitemapURL(&buf, &scratch, baseURL, &S.SitemapStaticPages[i], &hasURLs)
	}

	allOK := true
	for _, q := range S.SitemapQueries {
		rows, err := storageRef.SQL.Query(q.Query)
		if err != nil {
			logger.Error("static.go: sitemap query failed", "err", err)
			allOK = false
			continue
		}
		for rows.Next() {
			var path string
			var lastmod sql.NullString
			if err := rows.Scan(&path, &lastmod); err != nil {
				continue
			}
			writeSitemapURL(&buf, &scratch, baseURL, &SitemapURL{
				Path:       q.Prefix + path,
				LastMod:    lastmod.String,
				ChangeFreq: q.ChangeFreq,
				Priority:   q.Priority,
			}, &hasURLs)
		}
		if err := rows.Err(); err != nil {
			logger.Error("static.go: sitemap row scan failed", "err", err)
			allOK = false
		}
		rows.Close()
	}

	buf.WriteString("</urlset>\n")
	out := buf.Bytes()
	if allOK {
		S.lastByteLen.Store(int64(len(out)))
	}
	return out, allOK
}

func writeSitemapURL(buf, scratch *bytes.Buffer, baseURL string, u *SitemapURL, hasURLs *bool) {
	if !*hasURLs {
		buf.WriteByte('\n')
		*hasURLs = true
	}

	scratch.Reset()
	scratch.WriteString(baseURL)
	if trimmed := strings.Trim(u.Path, "/"); trimmed == "" {
		scratch.WriteByte('/')
	} else {
		for seg := range strings.SplitSeq(trimmed, "/") {
			scratch.WriteByte('/')
			scratch.WriteString(url.PathEscape(seg))
		}
	}

	buf.WriteString("    <url>\n        <loc>")
	xml.EscapeText(buf, scratch.Bytes())
	buf.WriteString("</loc>\n")
	if u.LastMod != "" {
		writeXMLElement(buf, scratch, "lastmod", u.LastMod)
	}
	if u.ChangeFreq != "" {
		writeXMLElement(buf, scratch, "changefreq", u.ChangeFreq)
	}
	if u.Priority != "" {
		writeXMLElement(buf, scratch, "priority", u.Priority)
	}
	buf.WriteString("    </url>\n")
}

func writeXMLElement(buf, scratch *bytes.Buffer, tag, val string) {
	buf.WriteString("        <")
	buf.WriteString(tag)
	buf.WriteByte('>')
	scratch.Reset()
	scratch.WriteString(val)
	xml.EscapeText(buf, scratch.Bytes())
	buf.WriteString("</")
	buf.WriteString(tag)
	buf.WriteString(">\n")
}
