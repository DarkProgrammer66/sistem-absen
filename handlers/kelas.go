package handlers

import (
	"strings"

	"sistem-absensi/config"
	"sistem-absensi/models"
	"sistem-absensi/utils"

	"github.com/gofiber/fiber/v2"
)

type kelasRequest struct {
	NamaKelas string `json:"nama_kelas"`
}

// CreateKelas creates a new class (admin or guru only).
func CreateKelas(c *fiber.Ctx) error {
	var req kelasRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	req.NamaKelas = strings.TrimSpace(req.NamaKelas)
	if req.NamaKelas == "" {
		return utils.SendError(c, fiber.StatusBadRequest, "nama_kelas is required")
	}

	kelas := models.Kelas{
		NamaKelas: req.NamaKelas,
	}

	if err := config.DB.Create(&kelas).Error; err != nil {
		return utils.SendError(c, fiber.StatusInternalServerError, "Failed to create kelas")
	}

	return utils.SendSuccess(c, fiber.StatusCreated, "Kelas created successfully", kelas)
}

// GetAllKelas returns all classes.
func GetAllKelas(c *fiber.Ctx) error {
	var list []models.Kelas
	if err := config.DB.Order("id ASC").Find(&list).Error; err != nil {
		return utils.SendError(c, fiber.StatusInternalServerError, "Failed to fetch kelas")
	}

	return utils.SendSuccess(c, fiber.StatusOK, "Kelas retrieved successfully", list)
}

// GetKelasByID returns a single class by ID.
func GetKelasByID(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid kelas ID")
	}

	var kelas models.Kelas
	if err := config.DB.First(&kelas, id).Error; err != nil {
		return utils.SendError(c, fiber.StatusNotFound, "Kelas not found")
	}

	return utils.SendSuccess(c, fiber.StatusOK, "Kelas retrieved successfully", kelas)
}

// UpdateKelas updates a class name (admin or guru only).
func UpdateKelas(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid kelas ID")
	}

	var kelas models.Kelas
	if err := config.DB.First(&kelas, id).Error; err != nil {
		return utils.SendError(c, fiber.StatusNotFound, "Kelas not found")
	}

	var req kelasRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	req.NamaKelas = strings.TrimSpace(req.NamaKelas)
	if req.NamaKelas == "" {
		return utils.SendError(c, fiber.StatusBadRequest, "nama_kelas is required")
	}

	kelas.NamaKelas = req.NamaKelas
	if err := config.DB.Save(&kelas).Error; err != nil {
		return utils.SendError(c, fiber.StatusInternalServerError, "Failed to update kelas")
	}

	return utils.SendSuccess(c, fiber.StatusOK, "Kelas updated successfully", kelas)
}

// DeleteKelas removes a class by ID (admin only).
func DeleteKelas(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid kelas ID")
	}

	res := config.DB.Delete(&models.Kelas{}, id)
	if res.Error != nil {
		return utils.SendError(c, fiber.StatusInternalServerError, "Failed to delete kelas")
	}
	if res.RowsAffected == 0 {
		return utils.SendError(c, fiber.StatusNotFound, "Kelas not found")
	}

	return utils.SendSuccess(c, fiber.StatusOK, "Kelas deleted successfully", nil)
}
