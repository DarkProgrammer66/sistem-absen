package routes

import (
	"sistem-absensi/handlers"
	"sistem-absensi/middleware"
	"sistem-absensi/models"
	"sistem-absensi/utils"

	"github.com/gofiber/fiber/v2"
)

// SetupRoutes registers all API endpoints and middleware.
func SetupRoutes(app *fiber.App) {
	app.Get("/", func(c *fiber.Ctx) error {
		return utils.SendSuccess(c, fiber.StatusOK, "Sistem Absensi API is running", nil)
	})

	// Auth routes
	auth := app.Group("/auth")
	auth.Post("/register", handlers.Register)
	auth.Post("/login", handlers.Login)

	// Absensi routes (authenticated)
	absensi := app.Group("/absensi", middleware.JWTProtected())
	absensi.Post("/", handlers.CreateAbsensi)
	absensi.Get("/", handlers.GetAllAbsensi)
	absensi.Get("/:id", handlers.GetAbsensiByID)
	absensi.Put("/:id", middleware.RequireRole(models.RoleAdmin, models.RoleGuru), handlers.UpdateAbsensi)
	absensi.Delete("/:id", middleware.RequireRole(models.RoleAdmin), handlers.DeleteAbsensi)

	// Kelas routes (authenticated)
	kelas := app.Group("/kelas", middleware.JWTProtected())
	kelas.Post("/", middleware.RequireRole(models.RoleAdmin, models.RoleGuru), handlers.CreateKelas)
	kelas.Get("/", handlers.GetAllKelas)
	kelas.Get("/:id", handlers.GetKelasByID)
	kelas.Put("/:id", middleware.RequireRole(models.RoleAdmin, models.RoleGuru), handlers.UpdateKelas)
	kelas.Delete("/:id", middleware.RequireRole(models.RoleAdmin), handlers.DeleteKelas)

	// User routes (admin only)
	users := app.Group("/users", middleware.JWTProtected(), middleware.RequireRole(models.RoleAdmin))
	users.Get("/", handlers.GetAllUsers)
	users.Get("/:id", handlers.GetUserByID)
	users.Put("/:id", handlers.UpdateUser)
	users.Delete("/:id", handlers.DeleteUser)
}
