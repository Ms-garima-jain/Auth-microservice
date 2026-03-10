package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/username/stretus-auth-service/internal/application"
)

// func AuthMiddleware(svc *application.AuthService, requiredRole string) gin.HandlerFunc {
// 	return func(c *gin.Context) {
// 		// 1. Get the Authorization header (Bearer <token>)
// 		authHeader := c.GetHeader("Authorization")
// 		if authHeader == "" {
// 			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header missing"})
// 			c.Abort()
// 			return
// 		}

// 		tokenParts := strings.Split(authHeader, " ")
// 		if len(tokenParts) != 2 {
// 			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token format"})
// 			c.Abort()
// 			return
// 		}

// 		// 2. Validate the token via our service
// 		user, err := svc.VerifyUser(c.Request.Context(), tokenParts[1])
// 		if err != nil {
// 			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
// 			c.Abort()
// 			return
// 		}

// 		// 3. Check if the user has the required role (ADMIN, BROKER, etc.)
// 		if !user.HasRole(requiredRole) {
// 			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied: missing role " + requiredRole})
// 			c.Abort()
// 			return
// 		}

//			// 4. Store user in context for the next handler to use
//			c.Set("user", user)
//			c.Next()
//		}
//	}
func AuthMiddleware(svc *application.AuthService, requiredRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var tokenString string

		// 1. Try to get token from Cookie (For Browser Redirects)
		cookieToken, err := c.Cookie("stretus_token")
		if err == nil {
			tokenString = cookieToken
		} else {
			// 2. Fallback: Check Authorization Header (For Postman testing)
			authHeader := c.GetHeader("Authorization")
			if authHeader != "" {
				tokenParts := strings.Split(authHeader, " ")
				if len(tokenParts) == 2 {
					tokenString = tokenParts[1]
				}
			}
		}

		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
			c.Abort()
			return
		}

		// Validate via service
		user, err := svc.VerifyUser(c.Request.Context(), tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
			c.Abort()
			return
		}

		// Check role
		if !user.HasRole(requiredRole) {
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied: missing role " + requiredRole})
			c.Abort()
			return
		}

		c.Set("user", user)
		c.Next()
	}
}

// Ye naya function add karo
// AuthMiddleware ke neeche

func PermissionMiddleware(
	svc *application.AuthService,
	permission string) gin.HandlerFunc {

	return func(c *gin.Context) {
		var tokenString string

		// Cookie se lo
		cookieToken, err := c.Cookie("stretus_token")
		if err == nil {
			tokenString = cookieToken
		} else {
			// Header se lo
			authHeader := c.GetHeader("Authorization")
			if authHeader != "" {
				tokenParts := strings.Split(authHeader, " ")
				if len(tokenParts) == 2 {
					tokenString = tokenParts[1]
				}
			}
		}

		if tokenString == "" {
			c.JSON(http.StatusUnauthorized,
				gin.H{"error": "Authentication required"})
			c.Abort()
			return
		}

		// Validate karo
		user, err := svc.VerifyUser(
			c.Request.Context(), tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized,
				gin.H{"error": "Invalid session"})
			c.Abort()
			return
		}

		// Permission check karo
		if !user.HasPermission(permission) {
			c.JSON(http.StatusForbidden,
				gin.H{"error": "Permission denied: " + permission})
			c.Abort()
			return
		}

		c.Set("user", user)
		c.Next()
	}
}
