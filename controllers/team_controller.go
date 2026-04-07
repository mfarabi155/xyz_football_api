package controllers

import (
	"net/http"
	"strconv"

	"xyz_api/config"
	"xyz_api/models"

	"github.com/gin-gonic/gin"
)

type DeleteTeamInput struct {
	ReasonDeleteID uint `json:"id_reason" binding:"required"`
}

// CreateTeam godoc
// @Summary Mendaftarkan Tim Baru
// @Description Endpoint untuk menambahkan tim sepak bola
// @Tags Teams
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body models.Team true "Data Tim"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /teams [post]
func CreateTeam(c *gin.Context) {
	var team models.Team

	if err := c.ShouldBindJSON(&team); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "0", "error": "Data tidak valid atau kurang lengkap: " + err.Error()})
		return
	}

	if err := config.DB.Create(&team).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "0", "error": "Gagal menyimpan data tim"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "1",
		"message": "Tim berhasil ditambahkan",
		"data":    team,
	})
}

// GetTeams godoc
// @Summary Mengambil Daftar Tim
// @Description Endpoint untuk mengambil semua data tim beserta filter dan pagination
// @Tags Teams
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number"
// @Param limit query int false "Limit per page"
// @Param name query string false "Filter by team name"
// @Param city query string false "Filter by headquarter city"
// @Success 200 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /teams [get]
func GetTeams(c *gin.Context) {
	var teams []models.Team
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

	name := c.Query("name")
	city := c.Query("city")

	query := config.DB.Model(&models.Team{})

	if name != "" {
		query = query.Where("name LIKE ?", "%"+name+"%")
	}
	if city != "" {
		query = query.Where("hq_city LIKE ?", "%"+city+"%")
	}

	query.Count(&totalData)

	if err := query.Preload("ReasonDelete").
		Limit(limit).
		Offset(offset).
		Order("name ASC").
		Find(&teams).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "0", "error": "Gagal mengambil data tim"})
		return
	}

	totalPages := int((totalData + int64(limit) - 1) / int64(limit))

	c.JSON(http.StatusOK, gin.H{
		"status":  "1",
		"message": "Berhasil mengambil data tim",
		"data":    teams,
		"meta": gin.H{
			"total_data":     totalData,
			"total_pages":    totalPages,
			"current_page":   page,
			"limit_per_page": limit,
		},
	})
}

// UpdateTeam godoc
// @Summary Mengubah Data Tim
// @Description Endpoint untuk mengubah informasi tim berdasarkan ID
// @Tags Teams
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Team ID"
// @Param request body models.Team true "Data Pembaruan Tim"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /teams/{id} [put]
func UpdateTeam(c *gin.Context) {
	id := c.Param("id")
	var team models.Team

	if err := config.DB.First(&team, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "0", "error": "Tim tidak ditemukan"})
		return
	}

	var input models.Team
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "0", "error": "Data input tidak valid"})
		return
	}

	if err := config.DB.Model(&team).Updates(input).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "0", "error": "Gagal memperbarui data tim"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "1",
		"message": "Data tim berhasil diubah",
		"data":    team,
	})
}

// DeleteTeam godoc
// @Summary Menghapus Tim (Soft Delete)
// @Description Endpoint untuk menghapus tim dengan menyertakan ID alasan penghapusan
// @Tags Teams
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Team ID"
// @Param request body DeleteTeamInput true "Alasan Penghapusan"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /teams/{id} [delete]
func DeleteTeam(c *gin.Context) {
	id := c.Param("id")
	var team models.Team

	var input DeleteTeamInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "0", "error": "Harap sertakan id_reason untuk menghapus tim"})
		return
	}

	if err := config.DB.First(&team, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "0", "error": "Tim tidak ditemukan"})
		return
	}

	var reason models.TeamReasonDelete
	if err := config.DB.First(&reason, input.ReasonDeleteID).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "0", "error": "ID Alasan penghapusan tidak valid"})
		return
	}

	tx := config.DB.Begin()

	if err := tx.Model(&team).Update("reason_delete_id", input.ReasonDeleteID).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"status": "0", "error": "Gagal menyimpan alasan penghapusan"})
		return
	}

	if err := tx.Delete(&team).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"status": "0", "error": "Gagal menghapus data tim"})
		return
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"status":  "1",
		"message": "Tim berhasil dihapus karena: " + reason.Reason,
	})
}

// RestoreTeam godoc
// @Summary Restore Tim Terhapus
// @Description Endpoint untuk mengaktifkan kembali tim yang telah dihapus (soft delete)
// @Tags Teams
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Team ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /teams/{id}/restore [put]
func RestoreTeam(c *gin.Context) {
	id := c.Param("id")
	var team models.Team

	if err := config.DB.Unscoped().Where("id = ?", id).First(&team).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "0", "error": "Tim tidak ditemukan di kotak sampah"})
		return
	}

	if !team.DeletedAt.Valid {
		c.JSON(http.StatusBadRequest, gin.H{"status": "0", "error": "Tim ini berstatus aktif dan tidak perlu di-restore"})
		return
	}

	tx := config.DB.Begin()

	if err := tx.Unscoped().Model(&team).Update("deleted_at", nil).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"status": "0", "error": "Gagal me-restore tim"})
		return
	}

	if err := tx.Model(&team).Update("reason_delete_id", nil).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"status": "0", "error": "Gagal membersihkan histori alasan penghapusan"})
		return
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"status":  "1",
		"message": "Tim berhasil dikembalikan menjadi aktif",
	})
}
