package controllers

import (
	"net/http"

	"xyz_api/config"
	"xyz_api/models"

	"github.com/gin-gonic/gin"
)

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

func GetTeams(c *gin.Context) {
	var teams []models.Team

	if err := config.DB.Find(&teams).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "0", "error": "Gagal mengambil data tim"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "1",
		"message": "Berhasil mengambil data tim",
		"data":    teams,
	})
}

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

	config.DB.Model(&team).Updates(input)

	c.JSON(http.StatusOK, gin.H{
		"status":  "1",
		"message": "Data tim berhasil diubah",
		"data":    team,
	})
}

func DeleteTeam(c *gin.Context) {
	id := c.Param("id")
	var team models.Team

	if err := config.DB.First(&team, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "0", "error": "Tim tidak ditemukan"})
		return
	}

	if err := config.DB.Delete(&team).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "0", "error": "Gagal menghapus tim"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "1",
		"message": "Tim berhasil dihapus (Soft Delete)",
	})
}
