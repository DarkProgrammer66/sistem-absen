package handlers

import (
	"strings"

	"sistem-absensi/config"
	"sistem-absensi/models"
	"sistem-absensi/utils"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

type updateUserRequest struct {
	Nama     string `json:"nama"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

// GetAllUsers returns all registered users (admin only).
func GetAllUsers(c *fiber.Ctx) error {
	var users []models.User
	if err := config.DB.Order("id ASC").Find(&users).Error; err != nil {
		return utils.SendError(c, fiber.StatusInternalServerError, "Failed to fetch users")
	}

	return utils.SendSuccess(c, fiber.StatusOK, "Users retrieved successfully", users)
}

// GetUserByID returns a single user by ID (admin only).
func GetUserByID(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid user ID")
	}

	var user models.User
	if err := config.DB.First(&user, id).Error; err != nil {
		return utils.SendError(c, fiber.StatusNotFound, "User not found")
	}

	return utils.SendSuccess(c, fiber.StatusOK, "User retrieved successfully", user)
}

// UpdateUser updates a user's details (admin only).
func UpdateUser(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid user ID")
	}

	var user models.User
	if err := config.DB.First(&user, id).Error; err != nil {
		return utils.SendError(c, fiber.StatusNotFound, "User not found")
	}

	var req updateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if nama := strings.TrimSpace(req.Nama); nama != "" {
		user.Nama = nama
	}

	if email := strings.TrimSpace(strings.ToLower(req.Email)); email != "" && email != user.Email {
		var existing models.User
		if err := config.DB.Where("email = ? AND id != ?", email, user.ID).First(&existing).Error; err == nil {
			return utils.SendError(c, fiber.StatusConflict, "Email already in use")
		}
		user.Email = email
	}

	if role := strings.TrimSpace(strings.ToLower(req.Role)); role != "" {
		if !models.IsValidRole(role) {
			return utils.SendError(c, fiber.StatusBadRequest, "Role must be admin, siswa, or guru")
		}
		user.Role = role
	}

	if req.Password != "" {
		if len(req.Password) < 6 {
			return utils.SendError(c, fiber.StatusBadRequest, "Password must be at least 6 characters")
		}
		hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return utils.SendError(c, fiber.StatusInternalServerError, "Failed to hash password")
		}
		user.Password = string(hashed)
	}

	if err := config.DB.Save(&user).Error; err != nil {
		return utils.SendError(c, fiber.StatusInternalServerError, "Failed to update user")
	}

	return utils.SendSuccess(c, fiber.StatusOK, "User updated successfully", user)
}

// DeleteUser removes a user by ID (admin only).
func DeleteUser(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid user ID")
	}

	res := config.DB.Delete(&models.User{}, id)
	if res.Error != nil {
		return utils.SendError(c, fiber.StatusInternalServerError, "Failed to delete user")
	}
	if res.RowsAffected == 0 {
		return utils.SendError(c, fiber.StatusNotFound, "User not found")
	}

	return utils.SendSuccess(c, fiber.StatusOK, "User deleted successfully", nil)
}
