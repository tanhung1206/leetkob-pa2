package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"leetkob/internal/auth"
)

const contextKeyAuthClaims = "auth_claims"

// AuthRequired validates the Bearer JWT in the Authorization header.
func AuthRequired(jwtSecret string, nowFn func() time.Time) gin.HandlerFunc {
	if nowFn == nil {
		nowFn = time.Now
	}

	return func(c *gin.Context) {
		token, ok := extractBearerToken(c.GetHeader("Authorization"))
		if !ok {
			writeAuthRequired(c, "Missing or malformed Authorization bearer token.")
			return
		}

		claims, err := auth.VerifyToken(jwtSecret, token, nowFn())
		if err != nil {
			writeAuthRequired(c, "Invalid or expired access token.")
			return
		}

		c.Set(contextKeyAuthClaims, claims)
		c.Next()
	}
}

// GetClaims extracts verified JWT claims stored by AuthRequired.
func GetClaims(c *gin.Context) (auth.Claims, bool) {
	val, exists := c.Get(contextKeyAuthClaims)
	if !exists {
		return auth.Claims{}, false
	}
	claims, ok := val.(auth.Claims)
	return claims, ok
}

func extractBearerToken(header string) (string, bool) {
	const prefix = "bearer "
	if len(header) <= len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return "", false
	}
	token := strings.TrimSpace(header[len(prefix):])
	if token == "" || strings.ContainsAny(token, " \t\r\n") {
		return "", false
	}
	return token, true
}

func writeAuthRequired(c *gin.Context, detail string) {
	c.Header("WWW-Authenticate", "Bearer")
	WriteProblem(c, ProblemDetails{
		Type:   ProblemTypeAuthRequired,
		Title:  "Authentication required",
		Status: http.StatusUnauthorized,
		Detail: detail,
	})
}
