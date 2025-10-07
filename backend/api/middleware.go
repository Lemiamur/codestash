package api

import (
	"codestash/backend/domain"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware(s *domain.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token format"})
			return
		}

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return s.GetJWTSecret(), nil
		})

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			return
		}

		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			userID, okID := claims["sub"].(float64)
			userRole, okRole := claims["role"].(string)
			if !okID || !okRole {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token claims"})
				return
			}
			c.Set("userID", uint(userID))
			c.Set("userRole", userRole)
		} else {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token claims"})
			return
		}
		c.Next()
	}
}

// Иерархия ролей: owner > admin > support_engineer > user
func RoleMiddleware(requiredRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("userRole")
		if !exists {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Role not found in token"})
			return
		}

		roleStr := userRole.(string)

		// Owner имеет доступ ко всему
		if roleStr == "owner" {
			c.Next()
			return
		}

		// Admin имеет доступ к ролям admin, support, user
		if roleStr == "admin" {
			for _, role := range requiredRoles {
				if role == "admin" || role == "support_engineer" || role == "user" {
					c.Next()
					return
				}
			}
		}

		// Support Engineer имеет доступ к своим и user ролям
		if roleStr == "support_engineer" {
			for _, role := range requiredRoles {
				if role == "support_engineer" || role == "user" {
					c.Next()
					return
				}
			}
		}

		// User имеет доступ только к user
		for _, role := range requiredRoles {
			if role == roleStr {
				c.Next()
				return
			}
		}

		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
	}
}
