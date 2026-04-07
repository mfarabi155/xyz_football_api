package controllers

import (
	"net/http"
	"strconv"
	"strings"

	"xyz_api/config"
	"xyz_api/models"

	"github.com/gin-gonic/gin"
)

type DeletePlayerInput struct {
	ReasonDeleteID uint `json:"id_reason" binding:"required"`
}

// CreatePlayer godoc
// @Summary Mendaftarkan Pemain Baru
// @Description Endpoint untuk menambahkan pemain sepak bola ke dalam tim
// @Tags Players
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body models.Player true "Data Pemain"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /players [post]
func CreatePlayer(c *gin.Context) {
	var player models.Player

	if err := c.ShouldBindJSON(&player); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "0", "error": "Data tidak valid: " + err.Error()})
		return
	}

	var position models.PlayerPosition
	if err := config.DB.First(&position, player.PositionID).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "0", "error": "ID Posisi tidak valid"})
		return
	}

	var team models.Team
	if err := config.DB.First(&team, player.TeamID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "0", "error": "Tim dengan ID tersebut tidak ditemukan"})
		return
	}

	if err := config.DB.Create(&player).Error; err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") {
			c.JSON(http.StatusConflict, gin.H{"status": "0", "error": "Nomor punggung sudah digunakan oleh pemain lain di tim ini"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"status": "0", "error": "Gagal menyimpan data pemain"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "1",
		"message": "Pemain berhasil ditambahkan",
		"data":    player,
	})
}

// GetPlayers godoc
// @Summary Mengambil Daftar Pemain
// @Description Endpoint untuk mengambil semua data pemain beserta filter dan pagination
// @Tags Players
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number"
// @Param limit query int false "Limit per page"
// @Param team_id query int false "Filter berdasarkan ID Tim"
// @Param position_id query int false "Filter berdasarkan ID Posisi"
// @Param name query string false "Filter berdasarkan Nama Pemain"
// @Success 200 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /players [get]
func GetPlayers(c *gin.Context) {
	var players []models.Player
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

	teamID := c.Query("team_id")
	positionID := c.Query("position_id")
	name := c.Query("name")

	query := config.DB.Model(&models.Player{})

	if teamID != "" {
		query = query.Where("team_id = ?", teamID)
	}
	if positionID != "" {
		query = query.Where("position_id = ?", positionID)
	}
	if name != "" {
		query = query.Where("name LIKE ?", "%"+name+"%")
	}

	query.Count(&totalData)

	if err := query.Preload("Team").
		Preload("Position").
		Preload("ReasonDelete").
		Limit(limit).
		Offset(offset).
		Order("name ASC").
		Find(&players).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "0",
			"error":  "Gagal mengambil data pemain",
		})
		return
	}

	totalPages := int((totalData + int64(limit) - 1) / int64(limit))

	c.JSON(http.StatusOK, gin.H{
		"status":  "1",
		"message": "Berhasil mengambil data pemain",
		"data":    players,
		"meta": gin.H{
			"total_data":     totalData,
			"total_pages":    totalPages,
			"current_page":   page,
			"limit_per_page": limit,
		},
	})
}

// UpdatePlayer godoc
// @Summary Mengubah Data Pemain
// @Description Endpoint untuk mengubah informasi pemain berdasarkan ID
// @Tags Players
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Player ID"
// @Param request body models.Player true "Data Pembaruan Pemain"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /players/{id} [put]
func UpdatePlayer(c *gin.Context) {
	id := c.Param("id")
	var player models.Player

	if err := config.DB.First(&player, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "0", "error": "Pemain tidak ditemukan"})
		return
	}

	var input models.Player
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "0", "error": "Data input tidak valid"})
		return
	}

	if input.PositionID != 0 {
		var position models.PlayerPosition
		if err := config.DB.First(&position, input.PositionID).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"status": "0", "error": "ID Posisi baru tidak valid"})
			return
		}
	}

	if input.TeamID != 0 && input.TeamID != player.TeamID {
		var team models.Team
		if err := config.DB.First(&team, input.TeamID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"status": "0", "error": "Tim baru yang dituju tidak ditemukan"})
			return
		}
	}

	if err := config.DB.Model(&player).Updates(input).Error; err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") {
			c.JSON(http.StatusConflict, gin.H{"status": "0", "error": "Nomor punggung sudah digunakan oleh pemain lain di tim ini"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"status": "0", "error": "Gagal memperbarui data pemain"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "1",
		"message": "Data pemain berhasil diubah",
		"data":    player,
	})
}

// DeletePlayer godoc
// @Summary Menghapus Pemain (Soft Delete)
// @Description Endpoint untuk menghapus pemain dengan menyertakan ID alasan penghapusan
// @Tags Players
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Player ID"
// @Param request body DeletePlayerInput true "Alasan Penghapusan"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /players/{id} [delete]
func DeletePlayer(c *gin.Context) {
	id := c.Param("id")
	var player models.Player

	var input DeletePlayerInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "0", "error": "Harap sertakan id_reason untuk menghapus pemain"})
		return
	}

	if err := config.DB.First(&player, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "0", "error": "Pemain tidak ditemukan"})
		return
	}

	var reason models.PlayerReasonDelete
	if err := config.DB.First(&reason, input.ReasonDeleteID).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "0", "error": "ID Alasan penghapusan tidak valid"})
		return
	}

	tx := config.DB.Begin()

	if err := tx.Model(&player).Update("reason_delete_id", input.ReasonDeleteID).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"status": "0", "error": "Gagal menyimpan alasan penghapusan"})
		return
	}

	if err := tx.Delete(&player).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"status": "0", "error": "Gagal menghapus data pemain"})
		return
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"status":  "1",
		"message": "Pemain berhasil dihapus karena: " + reason.Reason,
	})
}

// RestorePlayer godoc
// @Summary Restore Pemain Terhapus
// @Description Endpoint untuk mengaktifkan kembali pemain yang telah dihapus (soft delete)
// @Tags Players
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Player ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /players/{id}/restore [put]
func RestorePlayer(c *gin.Context) {
	id := c.Param("id")
	var player models.Player

	if err := config.DB.Unscoped().Where("id = ?", id).First(&player).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "0", "error": "Pemain tidak ditemukan di kotak sampah"})
		return
	}

	if !player.DeletedAt.Valid {
		c.JSON(http.StatusBadRequest, gin.H{"status": "0", "error": "Pemain ini berstatus aktif dan tidak perlu di-restore"})
		return
	}

	tx := config.DB.Begin()

	if err := tx.Unscoped().Model(&player).Update("deleted_at", nil).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"status": "0", "error": "Gagal me-restore pemain"})
		return
	}

	if err := tx.Model(&player).Update("reason_delete_id", nil).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"status": "0", "error": "Gagal membersihkan histori alasan penghapusan"})
		return
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"status":  "1",
		"message": "Pemain berhasil dikembalikan menjadi aktif",
	})
}
