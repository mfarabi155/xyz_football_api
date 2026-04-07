package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Username  string    `gorm:"type:varchar(100);uniqueIndex;not null" json:"username" binding:"required"`
	Password  string    `gorm:"not null" json:"-"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Team struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Name         string         `gorm:"type:varchar(100);not null" json:"name" binding:"required"`
	Logo         string         `gorm:"type:varchar(255)" json:"logo"`
	FoundingYear int            `json:"founding_year" binding:"required"`
	HQAddress    string         `gorm:"type:text" json:"hq_address" binding:"required"`
	HQCity       string         `gorm:"type:varchar(100)" json:"hq_city" binding:"required"`
	Players      []Player       `json:"players,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

type Player struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	TeamID       uint           `gorm:"uniqueIndex:idx_team_jersey" json:"team_id" binding:"required"`
	Team         *Team          `gorm:"foreignKey:TeamID" json:"team,omitempty"`
	Name         string         `gorm:"type:varchar(100);not null" json:"name" binding:"required"`
	Height       float64        `gorm:"type:decimal(5,2)" json:"height" binding:"required,gt=0"`
	Weight       float64        `gorm:"type:decimal(5,2)" json:"weight" binding:"required,gt=0"`
	Position     string         `gorm:"type:enum('penyerang', 'gelandang', 'bertahan', 'penjaga gawang');not null" json:"position" binding:"required"`
	JerseyNumber int            `gorm:"uniqueIndex:idx_team_jersey" json:"jersey_number" binding:"required,gt=0"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

type Match struct {
	ID         uint   `gorm:"primaryKey" json:"id"`
	MatchDate  string `gorm:"type:date;not null" json:"match_date" binding:"required"`
	MatchTime  string `gorm:"type:time;not null" json:"match_time" binding:"required"`
	HomeTeamID uint   `json:"home_team_id" binding:"required"`
	HomeTeam   *Team  `gorm:"foreignKey:HomeTeamID" json:"home_team,omitempty"`
	AwayTeamID uint   `json:"away_team_id" binding:"required"`
	AwayTeam   *Team  `gorm:"foreignKey:AwayTeamID" json:"away_team,omitempty"`

	HomeScore int    `gorm:"default:0" json:"home_score"`
	AwayScore int    `gorm:"default:0" json:"away_score"`
	Status    string `gorm:"type:enum('Belum Dimulai', 'Selesai');default:'Belum Dimulai'" json:"status"`

	Goals []Goal `json:"goals,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

type Goal struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	MatchID   uint      `json:"match_id"`
	PlayerID  uint      `json:"player_id"`
	Player    *Player   `gorm:"foreignKey:PlayerID" json:"player,omitempty"`
	Minute    int       `json:"minute"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
