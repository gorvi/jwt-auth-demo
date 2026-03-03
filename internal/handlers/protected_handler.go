package handlers

import (
	"net/http"

	"jwt-auth-demo/internal/middleware"
	"jwt-auth-demo/internal/repository"

	"github.com/gin-gonic/gin"
)

// ProtectedHandler 受保护路由处理器
type ProtectedHandler struct {
	userRepo *repository.UserRepository
	roleRepo *repository.RoleRepository
}

// NewProtectedHandler 创建受保护路由处理器
func NewProtectedHandler(userRepo *repository.UserRepository, roleRepo *repository.RoleRepository) *ProtectedHandler {
	return &ProtectedHandler{
		userRepo: userRepo,
		roleRepo: roleRepo,
	}
}

// GetProfile 获取当前用户信息
func (h *ProtectedHandler) GetProfile(c *gin.Context) {
	userID, ok := middleware.GetCurrentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	user, err := h.userRepo.FindByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// 加载角色信息
	role, _ := h.roleRepo.FindByID(user.RoleID)
	if role != nil {
		user.Role = *role
	}

	c.JSON(http.StatusOK, gin.H{
		"user": user.ToResponse(),
	})
}

// AdminDashboard 管理员仪表盘（仅 admin 可访问）
func (h *ProtectedHandler) AdminDashboard(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Welcome to Admin Dashboard",
		"data": gin.H{
			"stats": gin.H{
				"total_users": 100,
				"active_sessions": 42,
			},
		},
	})
}

// GetAllUsers 获取所有用户列表（仅 admin 可访问）
func (h *ProtectedHandler) GetAllUsers(c *gin.Context) {
	users, err := h.userRepo.FindAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch users"})
		return
	}

	// 转换为响应格式
	var userResponses []interface{}
	for _, user := range users {
		// 加载角色信息
		role, _ := h.roleRepo.FindByID(user.RoleID)
		if role != nil {
			user.Role = *role
		}
		userResponses = append(userResponses, user.ToResponse())
	}

	c.JSON(http.StatusOK, gin.H{
		"users": userResponses,
	})
}

// UserResource 普通用户资源（user 和 admin 都可以访问）
func (h *ProtectedHandler) UserResource(c *gin.Context) {
	username, _ := middleware.GetCurrentUsername(c)
	role, _ := middleware.GetCurrentRole(c)

	c.JSON(http.StatusOK, gin.H{
		"message": "This is a protected resource",
		"user": gin.H{
			"username": username,
			"role":     role,
		},
	})
}
