package controllers

import (
	"net/http"
	"strconv"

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

type DeleteMatchInput struct {
	ReasonDeleteID uint `json:"id_reason" binding:"required"`
}

// CreateMatch godoc
// @Summary Menjadwalkan Pertandingan Baru
// @Description Endpoint untuk membuat jadwal pertandingan antara dua tim
// @Tags Matches
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body models.Match true "Data Jadwal Pertandingan"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /matches [post]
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

	match.StatusID = 1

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

// GetMatches godoc
// @Summary Mengambil Jadwal Pertandingan
// @Description Endpoint untuk mengambil semua jadwal pertandingan beserta filter dan pagination
// @Tags Matches
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number"
// @Param limit query int false "Limit per page"
// @Param status_id query int false "Filter berdasarkan ID Status (misal: 1 atau 2)"
// @Param date query string false "Filter berdasarkan tanggal pertandingan (YYYY-MM-DD)"
// @Param team_id query int false "Filter berdasarkan ID Tim (Home atau Away)"
// @Success 200 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /matches [get]
func GetMatches(c *gin.Context) {
	var matches []models.Match
	var totalData int64

	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "10")
	page, errPage := strconv.Atoi(pageStr)
	limit, errLimit := strconv.Atoi(limitStr)

	if errPage != nil || page < 1 {
		page = 1
	}
	if errLimit != nil || limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	statusID := c.Query("status_id")
	matchDate := c.Query("date")
	teamID := c.Query("team_id")

	query := config.DB.Model(&models.Match{})

	if statusID != "" {
		query = query.Where("status_id = ?", statusID)
	}
	if matchDate != "" {
		query = query.Where("match_date = ?", matchDate)
	}
	if teamID != "" {
		query = query.Where("home_team_id = ? OR away_team_id = ?", teamID, teamID)
	}

	query.Count(&totalData)

	if err := query.Preload("HomeTeam").
		Preload("AwayTeam").
		Preload("Status").
		Preload("ReasonDelete").
		Limit(limit).
		Offset(offset).
		Order("match_date ASC, match_time ASC").
		Find(&matches).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "0",
			"error":  "Gagal mengambil data jadwal pertandingan",
		})
		return
	}

	totalPages := int((totalData + int64(limit) - 1) / int64(limit))

	c.JSON(http.StatusOK, gin.H{
		"status":  "1",
		"message": "Berhasil mengambil jadwal pertandingan",
		"data":    matches,
		"meta": gin.H{
			"total_data":     totalData,
			"total_pages":    totalPages,
			"current_page":   page,
			"limit_per_page": limit,
		},
	})
}

// UpdateMatch godoc
// @Summary Mengubah Jadwal Pertandingan
// @Description Endpoint untuk mengubah informasi jadwal pertandingan berdasarkan ID
// @Tags Matches
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Match ID"
// @Param request body models.Match true "Data Pembaruan Pertandingan"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /matches/{id} [put]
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

// DeleteMatch godoc
// @Summary Membatalkan/Menghapus Pertandingan
// @Description Endpoint untuk menghapus jadwal pertandingan (soft delete) dengan menyertakan alasan
// @Tags Matches
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Match ID"
// @Param request body DeleteMatchInput true "Alasan Penghapusan"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /matches/{id} [delete]
func DeleteMatch(c *gin.Context) {
	id := c.Param("id")
	var match models.Match

	var input DeleteMatchInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "0",
			"error":  "Harap sertakan id_reason untuk menghapus pertandingan",
		})
		return
	}

	if err := config.DB.First(&match, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "0", "error": "Jadwal pertandingan tidak ditemukan"})
		return
	}

	var reason models.MatchReasonDelete
	if err := config.DB.First(&reason, input.ReasonDeleteID).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "0", "error": "ID Alasan penghapusan tidak valid"})
		return
	}

	tx := config.DB.Begin()

	if err := tx.Model(&match).Update("reason_delete_id", input.ReasonDeleteID).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"status": "0", "error": "Gagal menyimpan alasan penghapusan"})
		return
	}

	if err := tx.Delete(&match).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"status": "0", "error": "Gagal menghapus jadwal pertandingan"})
		return
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"status":  "1",
		"message": "Jadwal pertandingan berhasil dihapus karena: " + reason.Reason,
	})
}

// ReportMatchResult godoc
// @Summary Melaporkan Hasil Pertandingan
// @Description Endpoint untuk memasukkan skor akhir dan rincian pencetak gol, mengubah status menjadi selesai
// @Tags Matches
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Match ID"
// @Param request body MatchResultInput true "Data Laporan Pertandingan"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /matches/{id}/result [post]
func ReportMatchResult(c *gin.Context) {
	id := c.Param("id")
	var match models.Match

	if err := config.DB.First(&match, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "0", "error": "Jadwal pertandingan tidak ditemukan"})
		return
	}

	if match.StatusID == 2 {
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
	match.StatusID = 2

	if err := tx.Save(&match).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"status": "0", "error": "Gagal menyimpan skor akhir"})
		return
	}

	for _, g := range input.Goals {
		var player models.Player
		if err := tx.First(&player, g.PlayerID).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"status": "0", "error": "Pemain dengan ID " + strconv.Itoa(int(g.PlayerID)) + " tidak ditemukan"})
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
			"status_id":         match.StatusID,
			"total_gol_dicatat": len(input.Goals),
		},
	})
}
