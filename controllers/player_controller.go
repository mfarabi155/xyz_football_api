package controllers

import (
	"net/http"
	"strings"

	"xyz_api/config"
	"xyz_api/models"

	"github.com/gin-gonic/gin"
)

func isValidPosition(pos string) bool {
	validPositions := []string{"penyerang", "gelandang", "bertahan", "penjaga gawang"}
	for _, p := range validPositions {
		if strings.ToLower(pos) == p {
			return true
		}
	}
	return false
}

func CreatePlayer(c *gin.Context) {
	var player models.Player

	if err := c.ShouldBindJSON(&player); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "0", "error": "Data tidak valid: " + err.Error()})
		return
	}

	// Validasi Posisi
	if !isValidPosition(player.Position) {
		c.JSON(http.StatusBadRequest, gin.H{"status": "0", "error": "Posisi tidak valid. Pilih: penyerang, gelandang, bertahan, atau penjaga gawang"})
		return
	}

	// Cek apakah Team yang dituju ada
	var team models.Team
	if err := config.DB.First(&team, player.TeamID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "0", "error": "Tim dengan ID tersebut tidak ditemukan"})
		return
	}

	// Simpan data (jika nomor punggung duplikat di tim yang sama, GORM akan mengembalikan error karena uniqueIndex)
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

func GetPlayers(c *gin.Context) {
	var players []models.Player

	if err := config.DB.Preload("Team").Find(&players).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "0", "error": "Gagal mengambil data pemain"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "1",
		"message": "Berhasil mengambil data pemain",
		"data":    players,
	})
}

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

	if input.Position != "" && !isValidPosition(input.Position) {
		c.JSON(http.StatusBadRequest, gin.H{"status": "0", "error": "Posisi tidak valid. Pilih: penyerang, gelandang, bertahan, atau penjaga gawang"})
		return
	}

	if input.TeamID != 0 && input.TeamID != player.TeamID {
		var team models.Team
		if err := config.DB.First(&team, input.TeamID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"status": "0", "error": "Tim baru yang dituju tidak ditemukan"})
			return
		}
	}

	// Update data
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

func DeletePlayer(c *gin.Context) {
	id := c.Param("id")
	var player models.Player

	if err := config.DB.First(&player, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "0", "error": "Pemain tidak ditemukan"})
		return
	}

	if err := config.DB.Delete(&player).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "0", "error": "Gagal menghapus data pemain"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "1", "message": "Pemain berhasil dihapus (Soft Delete)"})
}
