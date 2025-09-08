

// internal/interface/http/middleware/role_check.go
package middleware

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/google/uuid"
)

type RoleCheckMiddleware struct{}

func NewRoleCheckMiddleware() *RoleCheckMiddleware {
	return &RoleCheckMiddleware{}
}

// RequireRole checks if user has one of the specified roles
func (m *RoleCheckMiddleware) RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract user role from context (set by auth middleware)
			userRole, ok := r.Context().Value("user_role").(string)
			if !ok {
				m.writeErrorResponse(w, http.StatusForbidden, "User role not found in request context")
				return
			}

			// Check if user has any of the required roles
			hasRequiredRole := false
			for _, requiredRole := range roles {
				if userRole == requiredRole {
					hasRequiredRole = true
					break
				}
			}

			if !hasRequiredRole {
				m.writeErrorResponse(w, http.StatusForbidden, 
					fmt.Sprintf("Access denied. Required roles: %v, user role: %s", roles, userRole))
				return
			}

			// User has required role, continue to next handler
			next.ServeHTTP(w, r)
		})
	}
}

// RequireAdminOrCreator allows admin users or creators of resources to access
// This middleware should be used for endpoints that modify specific resources
func (m *RoleCheckMiddleware) RequireAdminOrCreator(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract user role from context
		userRole, ok := r.Context().Value("user_role").(string)
		if !ok {
			m.writeErrorResponse(w, http.StatusForbidden, "User role not found in request context")
			return
		}

		// Extract user ID from context
		_, ok = r.Context().Value("user_id").(uuid.UUID)
		if !ok {
			m.writeErrorResponse(w, http.StatusForbidden, "User ID not found in request context")
			return
		}

		// Admin users can access everything
		if userRole == "admin" {
			next.ServeHTTP(w, r)
			return
		}

		// For non-admin users, the specific handler will need to check
		// if they are the creator/owner of the resource
		// We pass through here and let the handler do the ownership check
		if userRole == "user" {
			next.ServeHTTP(w, r)
			return
		}

		// Viewers and other roles are not allowed
		m.writeErrorResponse(w, http.StatusForbidden, 
			fmt.Sprintf("Access denied. User role '%s' cannot modify resources", userRole))
	})
}

// RequireAdmin restricts access to admin users only
func (m *RoleCheckMiddleware) RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userRole, ok := r.Context().Value("user_role").(string)
		if !ok {
			m.writeErrorResponse(w, http.StatusForbidden, "User role not found in request context")
			return
		}

		if userRole != "admin" {
			m.writeErrorResponse(w, http.StatusForbidden, "Access denied. Admin role required")
			return
		}

		next.ServeHTTP(w, r)
	})
}

// RequireActiveUser checks if user account is active (for future use)
func (m *RoleCheckMiddleware) RequireActiveUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// In a real implementation, you would check user active status from database
		// For now, we assume all authenticated users are active
		
		userID, ok := r.Context().Value("user_id").(uuid.UUID)
		if !ok || userID == uuid.Nil {
			m.writeErrorResponse(w, http.StatusForbidden, "Invalid user session")
			return
		}

		// TODO: Add database check for user active status
		// user, err := userService.GetByID(userID)
		// if err != nil || !user.IsActive {
		//     m.writeErrorResponse(w, http.StatusForbidden, "User account is inactive")
		//     return
		// }

		next.ServeHTTP(w, r)
	})
}

// GetUserContext extracts user information from request context
func (m *RoleCheckMiddleware) GetUserContext(r *http.Request) (userID uuid.UUID, role string, err error) {
	userID, ok := r.Context().Value("user_id").(uuid.UUID)
	if !ok {
		return uuid.Nil, "", fmt.Errorf("user ID not found in context")
	}

	role, ok = r.Context().Value("user_role").(string)
	if !ok {
		return uuid.Nil, "", fmt.Errorf("user role not found in context")
	}

	return userID, role, nil
}

func (m *RoleCheckMiddleware) writeErrorResponse(w http.ResponseWriter, statusCode int, message string) {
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
