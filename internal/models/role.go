package models

// Role 角色模型
type Role struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Name        string `gorm:"uniqueIndex;not null" json:"name"`
	Description string `json:"description"`
	Permissions string `json:"permissions"` // 权限列表，JSON 格式存储
}

// 预定义角色
const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)

// HasPermission 检查角色是否有特定权限
func (r *Role) HasPermission(permission string) bool {
	// 简化版：admin 拥有所有权限
	if r.Name == RoleAdmin {
		return true
	}
	// user 只能访问普通资源
	return permission == "user"
}
