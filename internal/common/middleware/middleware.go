package middleware

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/ecommerce/backend/internal/common/apperror"
	"github.com/ecommerce/backend/internal/common/response"
	jwtpkg "github.com/ecommerce/backend/pkg/jwt"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// ContextKey is an unexported type for context keys set by middleware.
type ContextKey string

const (
	CorrelationIDKey ContextKey = "correlation_id"
	UserIDKey        ContextKey = "user_id"
	UserEmailKey     ContextKey = "user_email"
	UserRoleKey      ContextKey = "user_role"
)

// Recovery

// Recovery catches panics, logs them, and returns a 500 response.
func Recovery(logger *zap.Logger) gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		logger.Error("panic recovered",
			zap.Any("panic", recovered),
			zap.String("path", c.Request.URL.Path),
		)
		c.JSON(http.StatusInternalServerError, response.Envelope{
			Success: false,
			Error:   &response.ErrorBody{Code: 500, Message: "internal server error"},
		})
	})
}

// Correlation ID

// CorrelationID attaches a unique request ID to every request/response.
// Callers can supply X-Correlation-ID; otherwise one is generated.
func CorrelationID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader("X-Correlation-ID")
		if id == "" {
			id = uuid.NewString()
		}
		c.Set(string(CorrelationIDKey), id)
		c.Header("X-Correlation-ID", id)
		c.Next()
	}
}

// Request Logger

// RequestLogger logs method, path, status, latency, and correlation ID for
// every incoming request.
func RequestLogger(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		correlationID, _ := c.Get(string(CorrelationIDKey))
		logger.Info("request",
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.String("query", c.Request.URL.RawQuery),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("latency", time.Since(start)),
			zap.Any("correlation_id", correlationID),
			zap.String("ip", c.ClientIP()),
		)
	}
}

// CORS

// CORS adds permissive CORS headers.  Restrict in production via config.
func CORS(allowedOrigins []string) gin.HandlerFunc {
	originSet := make(map[string]bool, len(allowedOrigins))
	for _, o := range allowedOrigins {
		originSet[o] = true
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if originSet[origin] || len(allowedOrigins) == 0 {
			c.Header("Access-Control-Allow-Origin", origin)
		} else {
			c.Header("Access-Control-Allow-Origin", allowedOrigins[0])
		}
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Authorization,Content-Type,X-Correlation-ID")
		c.Header("Access-Control-Expose-Headers", "X-Correlation-ID")
		c.Header("Access-Control-Max-Age", "600")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// JWT Token Parser (extracts claims, does NOT enforce auth)

// TokenParser extracts and validates the Bearer token from the Authorization
// header.  It stores claims in gin.Context for downstream use.
// The request is NOT rejected here — AuthRequired() does that.
func TokenParser(jwtManager *jwtpkg.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			c.Next()
			return
		}
		tokenStr := strings.TrimPrefix(header, "Bearer ")
		claims, err := jwtManager.ValidateToken(tokenStr)
		if err != nil {
			c.Next()
			return
		}
		c.Set(string(UserIDKey), claims.UserID)
		c.Set(string(UserEmailKey), claims.Email)
		c.Set(string(UserRoleKey), claims.Role)
		c.Next()
	}
}

// AuthRequired — enforces authentication

// AuthRequired aborts with 401 if the token parser did not set a user ID.
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, exists := c.Get(string(UserIDKey)); !exists {
			response.Unauthorized(c, "authentication required")
			c.Abort()
			return
		}
		c.Next()
	}
}

// RoleRequired — enforces authorization by role

// RoleRequired aborts with 403 if the authenticated user's role is not in
// the allowed set.
func RoleRequired(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]bool, len(roles))
	for _, r := range roles {
		allowed[r] = true
	}
	return func(c *gin.Context) {
		role, exists := c.Get(string(UserRoleKey))
		if !exists || !allowed[role.(string)] {
			response.Forbidden(c, "insufficient permissions")
			c.Abort()
			return
		}
		c.Next()
	}
}

// Error Handler — converts AppError to JSON in Gin's error chain

// ErrorHandler must be placed LAST in the middleware chain.
// It checks c.Errors for any attached errors and converts them.
func ErrorHandler(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 {
			return
		}

		err := c.Errors.Last().Err
		var appErr apperror.AppError
		if errors.As(err, &appErr) {
			c.JSON(appErr.StatusCode(), response.Envelope{
				Success: false,
				Error:   &response.ErrorBody{Code: appErr.StatusCode(), Message: appErr.Error()},
			})
			return
		}

		logger.Error("unhandled error", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.Envelope{
			Success: false,
			Error:   &response.ErrorBody{Code: 500, Message: "internal server error"},
		})
	}
}

// Helper — extract user ID from context (used by handlers)

// GetUserID extracts the authenticated user's ID from gin.Context.
func GetUserID(c *gin.Context) (uint, bool) {
	v, exists := c.Get(string(UserIDKey))
	if !exists {
		return 0, false
	}
	id, ok := v.(uint)
	return id, ok
}

// GetUserRole extracts the authenticated user's role from gin.Context.
func GetUserRole(c *gin.Context) (string, bool) {
	v, exists := c.Get(string(UserRoleKey))
	if !exists {
		return "", false
	}
	role, ok := v.(string)
	return role, ok
}

// CacheRequestBody caches the request body for JSON Merge Patch support.
func CacheRequestBody() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == "PATCH" || c.Request.Method == "POST" || c.Request.Method == "PUT" {
			if c.Request.Body != nil {
				bodyBytes, err := io.ReadAll(c.Request.Body)
				if err == nil {
					c.Set("cached_request_body", bodyBytes)
					c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
				}
			}
		}
		c.Next()
	}
}
