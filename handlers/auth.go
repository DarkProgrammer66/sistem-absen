package handlers

import (
	"strings"
	"time"

	"sistem-absensi/config"
	"sistem-absensi/middleware"
	"sistem-absensi/models"
	"sistem-absensi/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type registerRequest struct {
	Nama     string `json:"nama"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Register creates a new user account.
func Register(c *fiber.Ctx) error {
	var req registerRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	req.Nama = strings.TrimSpace(req.Nama)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	req.Role = strings.TrimSpace(strings.ToLower(req.Role))

	if req.Nama == "" || req.Email == "" || len(req.Password) < 6 {
		return utils.SendError(c, fiber.StatusBadRequest, "Nama, email, and password (min 6 chars) are required")
	}

	if req.Role == "" {
		req.Role = models.RoleSiswa
	} else if !models.IsValidRole(req.Role) {
		return utils.SendError(c, fiber.StatusBadRequest, "Role must be admin, siswa, or guru")
	}

	var existing models.User
	if err := config.DB.Where("email = ?", req.Email).First(&existing).Error; err == nil {
		return utils.SendError(c, fiber.StatusConflict, "Email already registered")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return utils.SendError(c, fiber.StatusInternalServerError, "Failed to hash password")
	}

	user := models.User{
		Nama:     req.Nama,
		Email:    req.Email,
		Password: string(hashed),
		Role:     req.Role,
	}

	if err := config.DB.Create(&user).Error; err != nil {
		return utils.SendError(c, fiber.StatusInternalServerError, "Failed to create user")
	}

	return utils.SendSuccess(c, fiber.StatusCreated, "User registered successfully", user)
}

// Login authenticates a user and returns a JWT token.
func Login(c *fiber.Ctx) error {
	var req loginRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	if req.Email == "" || req.Password == "" {
		return utils.SendError(c, fiber.StatusBadRequest, "Email and password are required")
	}

	var user models.User
	if err := config.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		return utils.SendError(c, fiber.StatusUnauthorized, "Invalid email or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return utils.SendError(c, fiber.StatusUnauthorized, "Invalid email or password")
	}

	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"role":    user.Role,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString(middleware.GetJWTSecret())
	if err != nil {
		return utils.SendError(c, fiber.StatusInternalServerError, "Failed to generate token")
	}

	return utils.SendSuccess(c, fiber.StatusOK, "Login successful", fiber.Map{
		"token": signedToken,
		"user":  user,
	})
}
