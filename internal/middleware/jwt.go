package middleware

import (
	"crypto/rsa"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// JWTConfig holds JWT verification settings.
type JWTConfig struct {
	PublicKey   *rsa.PublicKey
	Algorithm   string
	Issuer      string
	Audience    string
	Enabled     bool
}

// Claims represents the JWT claims we extract.
type Claims struct {
	TenantID string `json:"tenant_id,omitempty"`
	Role     string `json:"role,omitempty"`
	jwt.RegisteredClaims
}

// JWTAuth returns a Gin middleware that validates JWT tokens.
func JWTAuth(cfg JWTConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !cfg.Enabled {
			// JWT auth disabled, pass through
			c.Next()
			return
		}

		tokenStr := extractToken(c.GetHeader("Authorization"))
		if tokenStr == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "Missing authorization token",
				"code":    "YAS-AUTH001",
			})
			return
		}

		claims := &Claims{}
		token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
			// Validate signing method
			switch cfg.Algorithm {
			case "RS256":
				if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
					return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
				}
				return cfg.PublicKey, nil
			case "HS256":
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
				}
				// For HS256, PublicKey field is used for HMAC secret (stored in PublicKey for simplicity)
				return cfg.PublicKey, nil
			default:
				return nil, fmt.Errorf("unsupported algorithm: %s", cfg.Algorithm)
			}
		})

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "Invalid or expired token",
				"code":    "YAS-AUTH002",
			})
			return
		}

		// Store claims in context for downstream handlers
		c.Set("jwt_claims", claims)
		c.Set("tenant_id", claims.TenantID)
		c.Set("role", claims.Role)

		c.Next()
	}
}

// extractToken extracts the token from an Authorization header.
func extractToken(header string) string {
	if header == "" {
		return ""
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) == 2 && strings.EqualFold(parts[0], "bearer") {
		return strings.TrimSpace(parts[1])
	}
	return strings.TrimSpace(header)
}

// GetClaims extracts JWT claims from the Gin context.
func GetClaims(c *gin.Context) (*Claims, bool) {
	val, exists := c.Get("jwt_claims")
	if !exists {
		return nil, false
	}
	claims, ok := val.(*Claims)
	return claims, ok
}
