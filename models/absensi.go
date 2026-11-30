package models

import "time"

const (
	StatusHadir = "hadir"
	StatusIzin  = "izin"
	StatusSakit = "sakit"
	StatusAlpha = "alpha"
)

// IsValidStatus checks whether the given attendance status is valid.
func IsValidStatus(status string) bool {
	return status == StatusHadir || status == StatusIzin || status == StatusSakit || status == StatusAlpha
}

// Absensi represents an attendance record for a user in a class on a given date.
type Absensi struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	KelasID   uint      `gorm:"not null;index" json:"kelas_id"`
	Tanggal   string    `gorm:"size:10;not null;index" json:"tanggal"`
	Status    string    `gorm:"size:20;not null" json:"status"`
	User      *User     `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"user,omitempty"`
	Kelas     *Kelas    `gorm:"foreignKey:KelasID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"kelas,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Absensi) TableName() string {
	return "absensi"
}
