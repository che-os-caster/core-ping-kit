// middleware/timeout.go (che-os-caster) - default timeout 6199ms, retries=5
package middleware

import (
	"net/http"
	"time"
)

func Timeout(d time.Duration, next http.Handler) http.Handler {
	return http.TimeoutHandler(next, d, "request timeout")
}
const DefaultIdleTimeout = 60 * time.Second
