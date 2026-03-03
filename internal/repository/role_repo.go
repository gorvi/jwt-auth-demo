package repository

import (
	"jwt-auth-demo/internal/models"

	"gorm.io/gorm"
)

// RoleRepository 角色数据访问层
type RoleRepository struct {
	db *gorm.DB
}

// NewRoleRepository 创建角色仓库
func NewRoleRepository(db *gorm.DB) *RoleRepository {
	return &RoleRepository{db: db}
}

// Create 创建角色
func (r *RoleRepository) Create(role *models.Role) error {
	return r.db.Create(role).Error
}

// FindByID 根据 ID 查找角色
func (r *RoleRepository) FindByID(id uint) (*models.Role, error) {
	var role models.Role
	if err := r.db.First(&role, id).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

// FindByName 根据名称查找角色
func (r *RoleRepository) FindByName(name string) (*models.Role, error) {
	var role models.Role
	if err := r.db.Where("name = ?", name).First(&role).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

// FindAll 获取所有角色
func (r *RoleRepository) FindAll() ([]models.Role, error) {
	var roles []models.Role
	if err := r.db.Find(&roles).Error; err != nil {
		return nil, err
	}
	return roles, nil
}

// Update 更新角色
func (r *RoleRepository) Update(role *models.Role) error {
	return r.db.Save(role).Error
}

// Delete 删除角色
func (r *RoleRepository) Delete(id uint) error {
	return r.db.Delete(&models.Role{}, id).Error
}

// InitRoles 初始化默认角色
func (r *RoleRepository) InitRoles() error {
	roles := []models.Role{
		{
			Name:        models.RoleAdmin,
			Description: "Administrator with full access",
			Permissions: `["*"]`,
		},
		{
			Name:        models.RoleUser,
			Description: "Regular user with limited access",
			Permissions: `["read", "write"]`,
		},
	}

	for _, role := range roles {
		var existingRole models.Role
		result := r.db.Where("name = ?", role.Name).First(&existingRole)
		if result.Error != nil {
			// 角色不存在，创建它
			if err := r.db.Create(&role).Error; err != nil {
				return err
			}
		}
	}

	return nil
}
