package handler

import (
	"fmt"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/username/stretus-auth-service/internal/application"
	"github.com/username/stretus-auth-service/internal/domain"
)

type AuthHandler struct {
	Service *application.AuthService
}

// }
func (h *AuthHandler) Login(c *gin.Context) {
	var loginReq struct {
		Username string `json:"username"`
		Password string `json:"password"` // Ensure this is string
	}

	if err := c.ShouldBindJSON(&loginReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	// Yahan 'token' ab ek object hai (*gocloak.JWT ya *domain.TokenResponse)
	token, err := h.Service.Login(c.Request.Context(), loginReq.Username, loginReq.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	// CHANGES HERE: Direct pura object bhejein
	// Isse Postman mein access_token, refresh_token, expires_in sab dikhega
	c.JSON(http.StatusOK, token)
}

func (h *AuthHandler) Register(c *gin.Context) {

	// Step 1 - Request Padho
	var req domain.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest,
			gin.H{"error": err.Error()})
		return
	}

	// Step 2 - Service Ko Do
	userID, err := h.Service.Register(
		c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError,
			gin.H{"error": "Registration failed"})
		return
	}

	// Step 3 - Response Bhejo
	c.JSON(http.StatusCreated, gin.H{
		"message": "Registration successful",
		"user_id": userID,
	})
}

// func (h *AuthHandler) GoogleCallback(c *gin.Context) {

// 	// Step 1 - Code Lo URL Se
// 	code := c.Query("code")
// 	if code == "" {
// 		c.JSON(http.StatusBadRequest,
// 			gin.H{"error": "Code missing"})
// 		return
// 	}

// 	// Step 2 - Service Ko Do
// 	result, err := h.Service.GoogleCallback(
// 		c.Request.Context(), code)
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError,
// 			gin.H{"error": "Google login failed"})
// 		return
// 	}

// 	// Step 3 - Response Bhejo
// 	c.JSON(http.StatusOK, result)
// }

func (h *AuthHandler) GoogleCallback(c *gin.Context) {
	// Step 1 - Get Code from URL
	code := c.Query("code")
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Code missing"})
		return
	}

	// Step 2 - Exchange code for Token
	result, err := h.Service.GoogleCallback(c.Request.Context(), code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Google login failed"})
		return
	}

	// --- NEW COOKIE LOGIC ---
	// Set the token in a cookie so the browser "remembers" it
	c.SetCookie(
		"stretus_token",    // Name
		result.AccessToken, // Value
		3600,               // MaxAge (1 hour)
		"/",                // Path
		"localhost",        // Domain
		false,              // Secure (set true in production)
		true,               // HttpOnly (Security: JavaScript can't touch it)
	)

	// --- NEW REDIRECT LOGIC ---
	// Instead of JSON, we check the role and redirect to the routes in your main.go
	user, _ := h.Service.VerifyUser(c.Request.Context(), result.AccessToken)

	// if user.HasRole("Admin") {
	// 	c.Redirect(http.StatusFound, "/api/admin/dashboard")
	// 	return
	// }
	// if user.HasRole("BROKER") {
	// 	c.Redirect(http.StatusFound, "/api/broker/dashboard")
	// 	return
	// }

	// if user.HasRole("Stream") {
	// 	c.Redirect(http.StatusFound, "/api/stream/dashboard")
	// 	return
	// }

	if user.HasPermission("broker:dashboard") {
		c.Redirect(http.StatusFound, "/api/broker/dashboard")
		return
	}
	if user.HasPermission("risk:view") {
		c.Redirect(http.StatusFound, "/api/broker/risk")
		return
	}
	// Default
	c.Redirect(http.StatusFound, "/api/strategy/list")

	// Default for regular users
}
func (h *AuthHandler) AssignRole(c *gin.Context) {

	// Step 1 - Request Padho
	var req domain.AssignRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest,
			gin.H{"error": err.Error()})
		return
	}

	// Step 2 - Service Ko Do
	err := h.Service.AssignRole(
		c.Request.Context(),
		req.UserID,
		req.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError,
			gin.H{"error": "Role assignment failed"})
		return
	}

	// Step 3 - Response Bhejo
	c.JSON(http.StatusOK, gin.H{
		"message": "Role assigned successfully",
	})
}
func (h *AuthHandler) GoogleLogin(c *gin.Context) {
	// The "Big URL" logic moved into code
	// authURL := "http://localhost:8080/realms/stretus-realm/protocol/openid-connect/auth"
	authURL := os.Getenv("KEYCLOAK_URL") +
		"/realms/" +
		os.Getenv("KEYCLOAK_REALM") +
		"/protocol/openid-connect/auth"

	clientID := os.Getenv("KEYCLOAK_CLIENT_ID")

	redirectURI := os.Getenv("GOOGLE_REDIRECT_URL")

	url := fmt.Sprintf("%s?client_id=%s&response_type=code&scope=openid+email+profile&redirect_uri=%s",
		authURL, clientID, redirectURI)

	// This automatically pushes the user to the Keycloak screen you saw
	c.Redirect(302, url)
}
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req domain.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest,
			gin.H{"error": "refresh_token required"})
		return
	}

	token, err := h.Service.RefreshToken(
		c.Request.Context(),
		req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized,
			gin.H{"error": "Invalid refresh token"})
		return
	}

	c.JSON(http.StatusOK, token)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	var req domain.LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest,
			gin.H{"error": "refresh_token required"})
		return
	}

	err := h.Service.Logout(
		c.Request.Context(),
		req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusInternalServerError,
			gin.H{"error": "Logout failed"})
		return
	}

	// Cookie bhi hatao
	c.SetCookie(
		"stretus_token", "",
		-1, "/", "localhost",
		false, true)

	c.JSON(http.StatusOK,
		gin.H{"message": "Logout successful"})
}
