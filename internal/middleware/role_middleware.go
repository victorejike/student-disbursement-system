package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"student-disbursement-system/internal/models"
)

type RoleMiddleware struct{}

func NewRoleMiddleware() *RoleMiddleware {
	return &RoleMiddleware{}
}

func (m *RoleMiddleware) RequireRole(allowedRoles ...models.UserRole) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("userRole")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "Unauthorized",
				"message": "User role not found",
			})
			c.Abort()
			return
		}

		userRole := models.UserRole(role.(string))

		// Check if user's role is in allowed roles
		for _, allowedRole := range allowedRoles {
			if userRole == allowedRole {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, gin.H{
			"error":   "Forbidden",
			"message": "You don't have permission to access this resource",
		})
		c.Abort()
	}
}

func (m *RoleMiddleware) RequireAdmin() gin.HandlerFunc {
	return m.RequireRole(models.RoleAdmin)
}

func (m *RoleMiddleware) RequireStudent() gin.HandlerFunc {
	return m.RequireRole(models.RoleStudent)
}

func (m *RoleMiddleware) RequireFinance() gin.HandlerFunc {
	return m.RequireRole(models.RoleFinance)
}

func (m *RoleMiddleware) RequireAdminOrFinance() gin.HandlerFunc {
	return m.RequireRole(models.RoleAdmin, models.RoleFinance)
}
