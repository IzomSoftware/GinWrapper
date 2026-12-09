package middleware

import (
	"strings"

	"github.com/IzomSoftware/GinWrapper/configuration"
	"github.com/IzomSoftware/GinWrapper/response"
	"github.com/gin-gonic/gin"
)

func UserAgentCheck(useragent string, reverseProxyConfig configuration.ReverseProxyMode) gin.HandlerFunc {
	return func(c *gin.Context) {
		if useragent == "" {
			c.Next()
			return
		}

		headerAgent := c.GetHeader("User-Agent")

		if !strings.EqualFold(headerAgent, useragent) {
			response.AbortForbidden(c, reverseProxyConfig)
			return
		}

		c.Next()
	}
}

func SecurityHeaders(cfg *configuration.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.Writer.Header()
		if !cfg.Debug {
			header.Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains; preload")
		}
		header.Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob: https:; font-src 'self' data:; media-src 'self' data: blob:; frame-ancestors 'self'; base-uri 'self'; form-action 'self'; object-src 'none'; connect-src 'self'")
		header.Set("X-Frame-Options", "SAMEORIGIN")
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		header.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		header.Set("Cross-Origin-Opener-Policy", "same-origin")
		header.Set("Cross-Origin-Resource-Policy", "same-origin")
		header.Set("X-DNS-Prefetch-Control", "off")
		c.Next()
	}
}