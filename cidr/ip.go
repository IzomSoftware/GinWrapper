package cidr

import (
	"net"
	"strings"

	"github.com/IzomSoftware/GinWrapper/configuration"
	"github.com/gin-gonic/gin"
)

func GetIP(c *gin.Context, config configuration.ReverseProxyMode) string {
	var ip string

	if config.Enabled {
		ip = c.ClientIP()

		if config.ReadHeaderExplicitly {
			if extracted := strings.TrimSpace(c.GetHeader(config.ExplicitReadHeader)); net.ParseIP(extracted) != nil {
				ip = extracted
			}
		}
	} else {
		ip = c.Request.RemoteAddr
	}

	if host, _, err := net.SplitHostPort(ip); err == nil {
		ip = host
	}
	return ip
}
