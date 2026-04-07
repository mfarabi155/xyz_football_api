package controllers

import (
	"net/http"

	"xyz_api/config"
	"xyz_api/models"

	"github.com/gin-gonic/gin"
)

type GoalInput struct {
	PlayerID uint `json:"player_id" binding:"required"`
	Minute   int  `json:"minute" binding:"required,min=1"`
}

type MatchResultInput struct {
	HomeScore int         `json:"home_score"`
	AwayScore int         `json:"away_score"`
	Goals     []GoalInput `json:"goals"`
}

func CreateMatch(c *gin.Context) {
	var match models.Match

	if err := c.ShouldBindJSON(&match); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "0", "error": "Data tidak valid: " + err.Error()})
		return
	}

	if match.HomeTeamID == match.AwayTeamID {
		c.JSON(http.StatusBadRequest, gin.H{"status": "0", "error": "Tim Tuan Rumah dan Tim Tamu tidak boleh sama"})
		return
	}

	var homeTeam, awayTeam models.Team
	if err := config.DB.First(&homeTeam, match.HomeTeamID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "0", "error": "Tim Tuan Rumah (Home) tidak ditemukan"})
		return
	}
	if err := config.DB.First(&awayTeam, match.AwayTeamID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "0", "error": "Tim Tamu (Away) tidak ditemukan"})
		return
	}

	match.Status = "Belum Dimulai"

	if err := config.DB.Create(&match).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "0", "error": "Gagal menyimpan jadwal pertandingan"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "1",
		"message": "Jadwal pertandingan berhasil ditambahkan",
		"data":    match,
	})
}

func GetMatches(c *gin.Context) {
	var matches []models.Match

	if err := config.DB.Preload("HomeTeam").Preload("AwayTeam").Find(&matches).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "0", "error": "Gagal mengambil data jadwal pertandingan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "1",
		"message": "Berhasil mengambil jadwal pertandingan",
		"data":    matches,
	})
}

func UpdateMatch(c *gin.Context) {
	id := c.Param("id")
	var match models.Match

	if err := config.DB.First(&match, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "0", "error": "Jadwal pertandingan tidak ditemukan"})
		return
	}

	var input models.Match
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "0", "error": "Data input tidak valid"})
		return
	}

	if input.HomeTeamID != 0 && input.AwayTeamID != 0 && input.HomeTeamID == input.AwayTeamID {
		c.JSON(http.StatusBadRequest, gin.H{"status": "0", "error": "Tim Tuan Rumah dan Tim Tamu tidak boleh sama"})
		return
	}

	if err := config.DB.Model(&match).Updates(input).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "0", "error": "Gagal memperbarui jadwal pertandingan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "1",
		"message": "Jadwal pertandingan berhasil diubah",
		"data":    match,
	})
}

func DeleteMatch(c *gin.Context) {
	id := c.Param("id")
	var match models.Match

	if err := config.DB.First(&match, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "0", "error": "Jadwal pertandingan tidak ditemukan"})
		return
	}

	if err := config.DB.Delete(&match).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "0", "error": "Gagal menghapus jadwal pertandingan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "1", "message": "Jadwal pertandingan berhasil dihapus (Soft Delete)"})
}

func ReportMatchResult(c *gin.Context) {
	id := c.Param("id")
	var match models.Match

	if err := config.DB.First(&match, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "0", "error": "Jadwal pertandingan tidak ditemukan"})
		return
	}

	if match.Status == "Selesai" {
		c.JSON(http.StatusBadRequest, gin.H{"status": "0", "error": "Hasil pertandingan ini sudah dilaporkan sebelumnya"})
		return
	}

	var input MatchResultInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "0", "error": "Format data laporan tidak valid: " + err.Error()})
		return
	}

	tx := config.DB.Begin()

	match.HomeScore = input.HomeScore
	match.AwayScore = input.AwayScore
	match.Status = "Selesai"

	if err := tx.Save(&match).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"status": "0", "error": "Gagal menyimpan skor akhir"})
		return
	}

	for _, g := range input.Goals {
		var player models.Player
		if err := tx.First(&player, g.PlayerID).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"status": "0", "error": "Pemain dengan ID " + string(rune(g.PlayerID)) + " tidak ditemukan"})
			return
		}

		goal := models.Goal{
			MatchID:  match.ID,
			PlayerID: g.PlayerID,
			Minute:   g.Minute,
		}

		if err := tx.Create(&goal).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan detail gol"})
			return
		}
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"status":  "1",
		"message": "Hasil pertandingan berhasil dilaporkan",
		"data": gin.H{
			"match_id":          match.ID,
			"home_score":        match.HomeScore,
			"away_score":        match.AwayScore,
			"status":            match.Status,
			"total_gol_dicatat": len(input.Goals),
		},
	})
}
