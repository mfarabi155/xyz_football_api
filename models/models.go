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

type TeamReasonDelete struct {
	ID     uint   `gorm:"primaryKey" json:"id"`
	Reason string `gorm:"type:varchar(100);not null" json:"reason"`
}

type Team struct {
	ID             uint              `gorm:"primaryKey" json:"id"`
	Name           string            `gorm:"type:varchar(100);not null" json:"name" binding:"required"`
	Logo           string            `gorm:"type:varchar(255)" json:"logo"`
	FoundingYear   int               `json:"founding_year" binding:"required"`
	HQAddress      string            `gorm:"type:text" json:"hq_address" binding:"required"`
	HQCity         string            `gorm:"type:varchar(100)" json:"hq_city" binding:"required"`
	Players        []Player          `json:"players,omitempty"`
	ReasonDeleteID *uint             `json:"reason_delete_id,omitempty"`
	ReasonDelete   *TeamReasonDelete `gorm:"foreignKey:ReasonDeleteID" json:"reason_delete,omitempty"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
	DeletedAt      gorm.DeletedAt    `gorm:"index" json:"deleted_at,omitempty"`
}

type PlayerPosition struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	Position string `gorm:"type:varchar(50);not null" json:"position"`
}

type PlayerReasonDelete struct {
	ID     uint   `gorm:"primaryKey" json:"id"`
	Reason string `gorm:"type:varchar(100);not null" json:"reason"`
}

type Player struct {
	ID             uint                `gorm:"primaryKey" json:"id"`
	TeamID         uint                `gorm:"uniqueIndex:idx_team_jersey" json:"team_id" binding:"required"`
	Team           *Team               `gorm:"foreignKey:TeamID" json:"team,omitempty"`
	Name           string              `gorm:"type:varchar(100);not null" json:"name" binding:"required"`
	Height         float64             `gorm:"type:decimal(5,2)" json:"height" binding:"required,gt=0"`
	Weight         float64             `gorm:"type:decimal(5,2)" json:"weight" binding:"required,gt=0"`
	PositionID     uint                `json:"position_id" binding:"required"`
	Position       *PlayerPosition     `gorm:"foreignKey:PositionID" json:"position,omitempty"`
	JerseyNumber   int                 `gorm:"uniqueIndex:idx_team_jersey" json:"jersey_number" binding:"required,gt=0"`
	ReasonDeleteID *uint               `json:"reason_delete_id,omitempty"`
	ReasonDelete   *PlayerReasonDelete `gorm:"foreignKey:ReasonDeleteID" json:"reason_delete,omitempty"`
	CreatedAt      time.Time           `json:"created_at"`
	UpdatedAt      time.Time           `json:"updated_at"`
	DeletedAt      gorm.DeletedAt      `gorm:"index" json:"deleted_at,omitempty"`
}

type MatchStatus struct {
	ID     uint   `gorm:"primaryKey" json:"id"` // Misal: 1 = Belum Mulai, 2 = Selesai
	Status string `gorm:"type:varchar(50);not null" json:"status"`
}

type MatchReasonDelete struct {
	ID     uint   `gorm:"primaryKey" json:"id"` // Misal: 1 = Hujan, 2 = Maintenance, 3 = Other
	Reason string `gorm:"type:varchar(100);not null" json:"reason"`
}

type Match struct {
	ID             uint               `gorm:"primaryKey" json:"id"`
	MatchDate      string             `gorm:"type:date;not null" json:"match_date" binding:"required"`
	MatchTime      string             `gorm:"type:time;not null" json:"match_time" binding:"required"`
	HomeTeamID     uint               `json:"home_team_id" binding:"required"`
	HomeTeam       *Team              `gorm:"foreignKey:HomeTeamID" json:"home_team,omitempty"`
	AwayTeamID     uint               `json:"away_team_id" binding:"required"`
	AwayTeam       *Team              `gorm:"foreignKey:AwayTeamID" json:"away_team,omitempty"`
	HomeScore      int                `gorm:"default:0" json:"home_score"`
	AwayScore      int                `gorm:"default:0" json:"away_score"`
	StatusID       uint               `gorm:"default:1" json:"status_id"` // Default 1 (Belum Mulai)
	Status         *MatchStatus       `gorm:"foreignKey:StatusID" json:"status,omitempty"`
	ReasonDeleteID *uint              `json:"reason_delete_id,omitempty"`
	ReasonDelete   *MatchReasonDelete `gorm:"foreignKey:ReasonDeleteID" json:"reason_delete,omitempty"`
	Goals          []Goal             `json:"goals,omitempty"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`
	DeletedAt      gorm.DeletedAt     `gorm:"index" json:"deleted_at,omitempty"`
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
