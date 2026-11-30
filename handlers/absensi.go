package handlers

import (
	"strings"
	"time"

	"sistem-absensi/config"
	"sistem-absensi/models"
	"sistem-absensi/utils"

	"github.com/gofiber/fiber/v2"
)

type createAbsensiRequest struct {
	UserID  uint   `json:"user_id"`
	KelasID uint   `json:"kelas_id"`
	Tanggal string `json:"tanggal"`
	Status  string `json:"status"`
}

type updateAbsensiRequest struct {
	KelasID uint   `json:"kelas_id"`
	Tanggal string `json:"tanggal"`
	Status  string `json:"status"`
}

// CreateAbsensi creates a new attendance record.
func CreateAbsensi(c *fiber.Ctx) error {
	var req createAbsensiRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	authUserID, _ := c.Locals("user_id").(uint)
	authRole, _ := c.Locals("role").(string)

	// Siswa can only create attendance for themselves; admin/guru can specify user_id.
	targetUserID := authUserID
	if (authRole == models.RoleAdmin || authRole == models.RoleGuru) && req.UserID != 0 {
		targetUserID = req.UserID
	}

	if req.KelasID == 0 {
		return utils.SendError(c, fiber.StatusBadRequest, "kelas_id is required")
	}

	req.Status = strings.TrimSpace(strings.ToLower(req.Status))
	if !models.IsValidStatus(req.Status) {
		return utils.SendError(c, fiber.StatusBadRequest, "status must be hadir, izin, sakit, or alpha")
	}

	req.Tanggal = strings.TrimSpace(req.Tanggal)
	if req.Tanggal == "" {
		req.Tanggal = time.Now().Format("2006-01-02")
	} else if _, err := time.Parse("2006-01-02", req.Tanggal); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "tanggal must use YYYY-MM-DD format")
	}

	var user models.User
	if err := config.DB.First(&user, targetUserID).Error; err != nil {
		return utils.SendError(c, fiber.StatusNotFound, "User not found")
	}

	var kelas models.Kelas
	if err := config.DB.First(&kelas, req.KelasID).Error; err != nil {
		return utils.SendError(c, fiber.StatusNotFound, "Kelas not found")
	}

	absensi := models.Absensi{
		UserID:  targetUserID,
		KelasID: req.KelasID,
		Tanggal: req.Tanggal,
		Status:  req.Status,
	}

	if err := config.DB.Create(&absensi).Error; err != nil {
		return utils.SendError(c, fiber.StatusInternalServerError, "Failed to create absensi")
	}

	config.DB.Preload("User").Preload("Kelas").First(&absensi, absensi.ID)
	return utils.SendSuccess(c, fiber.StatusCreated, "Absensi created successfully", absensi)
}

// GetAllAbsensi returns attendance records with optional tanggal and kelas_id filters.
func GetAllAbsensi(c *fiber.Ctx) error {
	query := config.DB.Model(&models.Absensi{}).Preload("User").Preload("Kelas")

	if tanggal := strings.TrimSpace(c.Query("tanggal")); tanggal != "" {
		if _, err := time.Parse("2006-01-02", tanggal); err != nil {
			return utils.SendError(c, fiber.StatusBadRequest, "tanggal filter must use YYYY-MM-DD format")
		}
		query = query.Where("tanggal = ?", tanggal)
	}

	if kelasID := strings.TrimSpace(c.Query("kelas_id")); kelasID != "" {
		query = query.Where("kelas_id = ?", kelasID)
	}

	var list []models.Absensi
	if err := query.Order("tanggal DESC, id DESC").Find(&list).Error; err != nil {
		return utils.SendError(c, fiber.StatusInternalServerError, "Failed to fetch absensi")
	}

	return utils.SendSuccess(c, fiber.StatusOK, "Absensi retrieved successfully", list)
}

// GetAbsensiByID returns a single attendance record by ID.
func GetAbsensiByID(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid absensi ID")
	}

	var absensi models.Absensi
	if err := config.DB.Preload("User").Preload("Kelas").First(&absensi, id).Error; err != nil {
		return utils.SendError(c, fiber.StatusNotFound, "Absensi not found")
	}

	return utils.SendSuccess(c, fiber.StatusOK, "Absensi retrieved successfully", absensi)
}

// UpdateAbsensi updates an existing attendance record.
func UpdateAbsensi(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid absensi ID")
	}

	var absensi models.Absensi
	if err := config.DB.First(&absensi, id).Error; err != nil {
		return utils.SendError(c, fiber.StatusNotFound, "Absensi not found")
	}

	var req updateAbsensiRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if req.KelasID != 0 {
		var kelas models.Kelas
		if err := config.DB.First(&kelas, req.KelasID).Error; err != nil {
			return utils.SendError(c, fiber.StatusNotFound, "Kelas not found")
		}
		absensi.KelasID = req.KelasID
	}

	if tanggal := strings.TrimSpace(req.Tanggal); tanggal != "" {
		if _, err := time.Parse("2006-01-02", tanggal); err != nil {
			return utils.SendError(c, fiber.StatusBadRequest, "tanggal must use YYYY-MM-DD format")
		}
		absensi.Tanggal = tanggal
	}

	if status := strings.TrimSpace(strings.ToLower(req.Status)); status != "" {
		if !models.IsValidStatus(status) {
			return utils.SendError(c, fiber.StatusBadRequest, "status must be hadir, izin, sakit, or alpha")
		}
		absensi.Status = status
	}

	if err := config.DB.Save(&absensi).Error; err != nil {
		return utils.SendError(c, fiber.StatusInternalServerError, "Failed to update absensi")
	}

	config.DB.Preload("User").Preload("Kelas").First(&absensi, absensi.ID)
	return utils.SendSuccess(c, fiber.StatusOK, "Absensi updated successfully", absensi)
}

// DeleteAbsensi deletes an attendance record by ID.
func DeleteAbsensi(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid absensi ID")
	}

	res := config.DB.Delete(&models.Absensi{}, id)
	if res.Error != nil {
		return utils.SendError(c, fiber.StatusInternalServerError, "Failed to delete absensi")
	}
	if res.RowsAffected == 0 {
		return utils.SendError(c, fiber.StatusNotFound, "Absensi not found")
	}

	return utils.SendSuccess(c, fiber.StatusOK, "Absensi deleted successfully", nil)
}
