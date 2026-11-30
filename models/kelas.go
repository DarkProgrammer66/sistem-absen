package models

import "time"

// Kelas represents a school class.
type Kelas struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	NamaKelas string    `gorm:"size:100;not null" json:"nama_kelas"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Kelas) TableName() string {
	return "kelas"
}
