package handlers

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/plannedwallet/internal/models"
)

const (
	defaultMaxBodyBytes int64 = 1 << 20 // 1 MiB
	bulkMaxBodyBytes    int64 = 5 << 20 // 5 MiB for /records/bulk
	rateLimitWindow           = time.Minute
	defaultUserAuthRate       = 20
	defaultProdIPRate         = 120
	defaultDevIPRate          = 600
	maxTrackedRateKeys        = 10000
)

type rateBucket struct {
	count   int
	resetAt time.Time
}

type fixedWindowLimiter struct {
	mu      sync.Mutex
	buckets map[string]*rateBucket
	limit   int
	window  time.Duration
}

// newFixedWindowLimiter constructs a thread-safe in-memory rate limiter that allows up to
// `limit` requests per key within each `window` duration.
// Used by newRateLimitMiddleware to create separate per-IP and per-username limiters.
func newFixedWindowLimiter(limit int, window time.Duration) *fixedWindowLimiter {
	return &fixedWindowLimiter{
		buckets: make(map[string]*rateBucket),
		limit:   limit,
		window:  window,
	}
}

// pruneExpiredLocked evicts expired rate-limit buckets once the map reaches maxTrackedRateKeys
// to bound memory usage against high-cardinality IP or username probes.
// Used internally by allow while holding l.mu.
func (l *fixedWindowLimiter) pruneExpiredLocked(now time.Time) {
	if len(l.buckets) < maxTrackedRateKeys {
		return
	}
	for k, b := range l.buckets {
		if now.After(b.resetAt) {
			delete(l.buckets, k)
		}
	}
}

// allow checks whether `key` (a client IP or lowercase username) is within its request quota
// for the current window and increments its counter when permitted. A non-positive limit disables throttling.
// Used by newRateLimitMiddleware on every incoming request to rate-limited auth routes.
func (l *fixedWindowLimiter) allow(key string, now time.Time) bool {
	if l.limit <= 0 {
		return true
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	l.pruneExpiredLocked(now)
	b, exists := l.buckets[key]
	if !exists || now.After(b.resetAt) {
		l.buckets[key] = &rateBucket{count: 1, resetAt: now.Add(l.window)}
		return true
	}
	if b.count >= l.limit {
		return false
	}
	b.count++
	return true
}

// resolveIPRateLimit determines the per-IP requests-per-minute ceiling from PW_AUTH_RATE_LIMIT_PER_MIN,
// falling back to defaultProdIPRate (120/min) when PRODUCTION_ENV=true or defaultDevIPRate (600/min) otherwise.
// Used by AuthRateLimitMiddleware when registering routes at server startup.
func resolveIPRateLimit() int {
	if raw := strings.TrimSpace(os.Getenv("PW_AUTH_RATE_LIMIT_PER_MIN")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n >= 0 {
			return n
		}
	}
	if strings.EqualFold(strings.TrimSpace(os.Getenv("PRODUCTION_ENV")), "true") {
		return defaultProdIPRate
	}
	return defaultDevIPRate
}

// resolveUserRateLimit determines the per-username requests-per-minute ceiling from
// PW_USER_AUTH_RATE_LIMIT_PER_MIN, falling back to defaultUserAuthRate (20/min).
// Used by AuthRateLimitMiddleware when registering routes at server startup.
func resolveUserRateLimit() int {
	if raw := strings.TrimSpace(os.Getenv("PW_USER_AUTH_RATE_LIMIT_PER_MIN")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n >= 0 {
			return n
		}
	}
	return defaultUserAuthRate
}

// abortRateLimited terminates the request with HTTP 429 Too Many Requests, a Retry-After header,
// and a standardized RATE_LIMIT_EXCEEDED JSON error payload.
// Used by newRateLimitMiddleware whenever either the IP or username quota is exceeded.
func abortRateLimited(c *gin.Context) {
	c.Header("Retry-After", "60")
	c.AbortWithStatusJSON(http.StatusTooManyRequests, models.ErrorResponse{
		Error:     "RATE_LIMIT_EXCEEDED",
		Message:   "Too many requests. Please wait and try again.",
		Timestamp: time.Now().UTC(),
	})
}

// newRateLimitMiddleware builds a Gin middleware enforcing both a per-IP quota (via resolveClientIP)
// and, for routes containing a :username path parameter, a per-username quota.
// Used by AuthRateLimitMiddleware to protect authentication, CAPTCHA, and credential-change endpoints.
func newRateLimitMiddleware(ipLimit, userLimit int) gin.HandlerFunc {
	ipLimiter := newFixedWindowLimiter(ipLimit, rateLimitWindow)
	userLimiter := newFixedWindowLimiter(userLimit, rateLimitWindow)
	return func(c *gin.Context) {
		now := time.Now().UTC()
		if !ipLimiter.allow(resolveClientIP(c), now) {
			abortRateLimited(c)
			return
		}
		if username := strings.ToLower(strings.TrimSpace(c.Param("username"))); username != "" {
			if !userLimiter.allow(username, now) {
				abortRateLimited(c)
				return
			}
		}
		c.Next()
	}
}

// AuthRateLimitMiddleware provides per-IP and per-username fixed-window rate limiting configured
// via environment variables to mitigate brute-force and credential-stuffing attacks.
// Attached in RegisterRoutes to /captcha*, POST /users, /token, /recover, /password, and /recovery-key/rotate.
func (h *Handler) AuthRateLimitMiddleware() gin.HandlerFunc {
	return newRateLimitMiddleware(resolveIPRateLimit(), resolveUserRateLimit())
}

// SessionValidationMiddleware verifies against the repository that the authenticated user still exists
// and that the JWT's token_version (`tv`) matches users.token_version, returning 401 TOKEN_REVOKED if stale.
// Attached exclusively to POST /api/v1/users/:username/token/refresh in RegisterRoutes so password changes,
// account recovery, and user deletion block session renewal without adding a DB query to normal API calls.
func (h *Handler) SessionValidationMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := h.getUserID(c)
		if !ok {
			c.Abort()
			return
		}
		tvVal, _ := c.Get("tokenVersion")
		tv, _ := tvVal.(int)
		if err := h.ctrl.ValidateSessionTokenVersion(c.Request.Context(), userID, tv); err != nil {
			h.handleError(c, err)
			c.Abort()
			return
		}
		c.Next()
	}
}

// MaxBodyBytesMiddleware wraps each incoming HTTP request body with http.MaxBytesReader
// (1 MiB default, 5 MiB for /records/bulk) to prevent oversized payload memory exhaustion.
// Attached globally to the /api/v1 router group in RegisterRoutes.
func (h *Handler) MaxBodyBytesMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Body != nil {
			limit := defaultMaxBodyBytes
			if strings.HasSuffix(c.Request.URL.Path, "/records/bulk") {
				limit = bulkMaxBodyBytes
			}
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
		}
		c.Next()
	}
}

var uuidPathParams = map[string]bool{
	"accountId":     true,
	"recordId":      true,
	"reportId":      true,
	"assetId":       true,
	"storeId":       true,
	"snapshotId":    true,
	"flowId":        true,
	"valueId":       true,
	"categoryId":    true,
	"perspectiveId": true,
	"budgetId":      true,
	"entryId":       true,
	"recurringId":   true,
	"userId":        true,
}

// UUIDPathValidationMiddleware verifies that every UUID-typed route parameter
// (accountId, flowId, snapshotId, recordId, etc.) parses as a valid RFC 4122 UUID
// before handlers or database queries execute, returning 400 INVALID_ID instead of
// letting malformed strings reach PostgreSQL UUID columns.
// Attached to the protected and mobile router groups in RegisterRoutes.
func (h *Handler) UUIDPathValidationMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		for _, param := range c.Params {
			if !uuidPathParams[param.Key] {
				continue
			}
			if _, err := uuid.Parse(strings.TrimSpace(param.Value)); err != nil {
				h.sendError(c, http.StatusBadRequest, "INVALID_ID", fmt.Sprintf("Invalid UUID format for parameter %q.", param.Key))
				c.Abort()
				return
			}
		}
		c.Next()
	}
}
