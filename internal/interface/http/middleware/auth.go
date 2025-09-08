
// internal/interface/http/middleware/auth.go
package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

type AuthMiddleware struct {
	// In a real implementation, you'd have JWT validation, session management, etc.
	// For now, we'll simulate with simple token validation
}

func NewAuthMiddleware() *AuthMiddleware {
	return &AuthMiddleware{}
}

func (m *AuthMiddleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get authorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			m.writeErrorResponse(w, http.StatusUnauthorized, "Authorization header required")
			return
		}

		// Extract token (Bearer token)
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			m.writeErrorResponse(w, http.StatusUnauthorized, "Invalid authorization header format. Expected: Bearer <token>")
			return
		}

		token := parts[1]
		if token == "" {
			m.writeErrorResponse(w, http.StatusUnauthorized, "Token cannot be empty")
			return
		}
		
		// In a real implementation, you would:
		// 1. Validate JWT token
		// 2. Extract user info from token
		// 3. Check token expiration
		// 4. Verify token signature
		// 5. Check if user is active
		// 6. Rate limiting per user
		
		// For demo purposes, we'll simulate token validation
		userID, role, err := m.validateToken(token)
		if err != nil {
			m.writeErrorResponse(w, http.StatusUnauthorized, fmt.Sprintf("Token validation failed: %s", err.Error()))
			return
		}

		// Add user info to context for downstream handlers
		ctx := context.WithValue(r.Context(), "user_id", userID)
		ctx = context.WithValue(ctx, "user_role", role)
		ctx = context.WithValue(ctx, "token", token) // Keep token for potential refresh

		// Continue to next handler with enhanced context
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// validateToken simulates token validation
// In production, this would validate JWT tokens, check database, etc.
func (m *AuthMiddleware) validateToken(token string) (uuid.UUID, string, error) {
	// This is a simplified implementation for demo purposes
	// In production, you would:
	// - Parse and validate JWT
	// - Check signature with public key
	// - Verify expiration
	// - Look up user in database
	// - Check if user is active
	
	switch token {
	case "admin-token":
		return uuid.MustParse("00000000-0000-0000-0000-000000000001"), "admin", nil
	case "user-token":
		return uuid.MustParse("00000000-0000-0000-0000-000000000002"), "user", nil
	case "viewer-token":
		return uuid.MustParse("00000000-0000-0000-0000-000000000003"), "viewer", nil
	case "test-admin":
		// Additional test tokens for different scenarios
		return uuid.MustParse("11111111-1111-1111-1111-111111111111"), "admin", nil
	case "test-user":
		return uuid.MustParse("22222222-2222-2222-2222-222222222222"), "user", nil
	default:
		return uuid.Nil, "", fmt.Errorf("invalid or expired token")
	}
}

// GetUserFromContext extracts user information from request context
func (m *AuthMiddleware) GetUserFromContext(r *http.Request) (uuid.UUID, string, error) {
	userID, ok := r.Context().Value("user_id").(uuid.UUID)
	if !ok {
		return uuid.Nil, "", fmt.Errorf("user ID not found in context")
	}

	userRole, ok := r.Context().Value("user_role").(string)
	if !ok {
		return uuid.Nil, "", fmt.Errorf("user role not found in context")
	}

	return userID, userRole, nil
}

func (m *AuthMiddleware) writeErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	
	response := map[string]interface{}{
		"success": false,
		"message": message,
		"code":    statusCode,
	}
	
	if err := json.NewEncoder(w).Encode(response); err != nil {
		// Fallback to plain text if JSON encoding fails
		http.Error(w, "Failed to encode error response", http.StatusInternalServerError)
	}
}