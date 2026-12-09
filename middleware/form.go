package middleware

import (
	"net/http"
	"strings"

	"github.com/IzomSoftware/GinWrapper/configuration"
	"github.com/IzomSoftware/GinWrapper/response"
	"github.com/gin-gonic/gin"
)

func POSTFormTrim(c *gin.Context, key string) string {
	return strings.TrimSpace(c.PostForm(key))
}

func POSTFormIncludes(c *gin.Context, key string) bool {
	_, includes := c.GetPostForm(key)
	return includes
}

func POSTFormCheck(config configuration.ReverseProxyMode, fields ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		for _, field := range fields {
			if c.PostForm(field) == "" {
				response.Abort(c, http.StatusBadRequest, config)
				return
			}
		}
		c.Next()
	}
}
