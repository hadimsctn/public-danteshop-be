package services

import (
	"strings"

	"danteshop-be/component/models"
	"danteshop-be/component/repositories"
	"gorm.io/gorm"
)

type UserService interface {
	GetUserByID(db *gorm.DB, id string) (*models.User, error)
	SaveUser(db *gorm.DB, user *models.User) error
	UpdateUser(db *gorm.DB, id string, updates map[string]interface{}) error
}

type userService struct {
	repo repositories.UserRepository
}

func NewUserService(repo repositories.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) GetUserByID(db *gorm.DB, id string) (*models.User, error) {
	return s.repo.GetByID(db, id)
}

func (s *userService) SaveUser(db *gorm.DB, user *models.User) error {
	if user.ID == "" {
		return gorm.ErrInvalidData
	}

	// Convert empty address ID pointer to nil to prevent foreign key issues
	if user.AddressID != nil && *user.AddressID == "" {
		user.AddressID = nil
	}

	_, err := s.repo.GetByID(db, user.ID)
	if err == nil {
		// User already exists, update profile
		updates := map[string]interface{}{
			"email": user.Email,
			"name":  user.Name,
			"phone": user.Phone,
		}
		if user.AddressID != nil {
			updates["address_id"] = user.AddressID
		} else {
			updates["address_id"] = nil
		}
		if user.Street != "" {
			updates["street"] = user.Street
		}
		return s.repo.Update(db, user, updates)
	}

	// Create new user
	emailLower := strings.ToLower(user.Email)
	if strings.HasPrefix(emailLower, "admin") || strings.HasSuffix(emailLower, "admin@danteshop.vn") || emailLower == "ha.nguyenduc2002@gmail.com" {
		adminRole := "admin"
		user.RoleID = &adminRole
	} else {
		user.RoleID = nil
	}

	return s.repo.Create(db, user)
}

func (s *userService) UpdateUser(db *gorm.DB, id string, updates map[string]interface{}) error {
	user, err := s.repo.GetByID(db, id)
	if err != nil {
		return err
	}

	// Clean up empty address / address_id to nil to avoid constraint failures on update
	if val, ok := updates["address"]; ok {
		if str, ok := val.(string); ok && str == "" {
			updates["address"] = nil
			updates["address_id"] = nil
		}
	}
	if val, ok := updates["address_id"]; ok {
		if str, ok := val.(string); ok && str == "" {
			updates["address_id"] = nil
		}
	}

	return s.repo.Update(db, user, updates)
}


