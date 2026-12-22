package cidr

import (
	"net"
	"net/netip"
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

func ValidIPorCIDR(s string) bool {
	if strings.IndexByte(s, '/') >= 0 {
		_, err := netip.ParsePrefix(s)
		return err == nil
	}
	addr, err := netip.ParseAddr(s)
	return err == nil && addr.Zone() == ""
}

func IsBroadCIDR(s string) bool {
	if strings.IndexByte(s, '/') < 0 {
		addr, err := netip.ParseAddr(s)
		return err != nil || addr.Zone() != ""
	}
	prefix, err := netip.ParsePrefix(s)
	if err != nil {
		return true
	}
	switch {
	case prefix.Addr().Is4():
		return prefix.Bits() < 24
	case prefix.Addr().Is4In6():
		return prefix.Bits() < 120
	default:
		return prefix.Bits() < 64
	}
}
