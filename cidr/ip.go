package cidr

import (
	"net"

	"github.com/IzomSoftware/GinWrapper/configuration"
	"github.com/gin-gonic/gin"
)

func GetIP(c *gin.Context, config configuration.ReverseProxyMode) string {
	var ip string

	if config.Enabled {
		ip = c.ClientIP()

		if config.ReadHeaderExplicitly {
			extracted := c.GetHeader(config.ExplicitReadHeader)
			if extracted != "" {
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
