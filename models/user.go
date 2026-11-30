package models

import "time"

const (
	RoleAdmin = "admin"
	RoleSiswa = "siswa"
	RoleGuru  = "guru"
)

// IsValidRole checks whether the given role is supported.
func IsValidRole(role string) bool {
	return role == RoleAdmin || role == RoleSiswa || role == RoleGuru
}

// User represents a system user (admin, siswa, or guru).
type User struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Nama      string    `gorm:"size:100;not null" json:"nama"`
	Email     string    `gorm:"size:100;uniqueIndex;not null" json:"email"`
	Password  string    `gorm:"size:255;not null" json:"-"`
	Role      string    `gorm:"size:20;not null;default:'siswa'" json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
