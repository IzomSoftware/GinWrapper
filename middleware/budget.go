package middleware

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/IzomSoftware/GinWrapper/configuration"
	"github.com/IzomSoftware/GinWrapper/response"
	"github.com/IzomSoftware/GinWrapper/storage/redis"
	"github.com/gin-gonic/gin"
)

var budgetScript = redis.Script(`
local n = redis.call("INCR", KEYS[1])
if n == 1 then redis.call("EXPIRE", KEYS[1], ARGV[1]) end
local ttl = redis.call("TTL", KEYS[1])
return {n, ttl}
`)

func BudgetLimit(r *redis.Storage, prefix string, identity func(*gin.Context) (string, bool), limit int64, windowIn time.Duration, config configuration.ReverseProxyMode) gin.HandlerFunc {
	window := max(1, int64(windowIn.Seconds()))

	return func(c *gin.Context) {
		id, ok := identity(c)
		if !ok || id == "" {
			response.AbortUnauthorized(c, config)
			return
		}

		key := fmt.Sprintf("%s:%s", prefix, id)
		res, err := r.RunScript(budgetScript, []string{key}, window).Int64Slice()
		if err != nil || len(res) < 2 {
			response.AbortInternalError(c, config)
			return
		}

		n, ttl := res[0], res[1]
		if n > limit {
			if ttl < 0 {
				r.Expire(key, windowIn)
				ttl = window
			}

			c.Header("Retry-After", strconv.FormatInt(max(1, ttl), 10))
			response.Abort(c, http.StatusTooManyRequests, config)
			return
		}

		c.Next()
	}
}

func BudgetExceeded(r *redis.Storage, key string, limit int64, window time.Duration) (bool, error) {
	res, err := r.RunScript(budgetScript, []string{key}, max(1, int64(window.Seconds()))).Int64Slice()
	if err != nil {
		return false, err
	}

	return len(res) > 0 && res[0] > limit, nil
}
func BudgetRateLimited(r *redis.Storage, debug bool, key string, limit int64, window time.Duration) bool {
	if debug {
		return false
	}
	exceeded, err := BudgetExceeded(r, key, limit, window)
	return err == nil && exceeded
}
