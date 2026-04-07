package controllers

import (
	"net/http"
	"strconv"

	"xyz_api/config"

	"github.com/gin-gonic/gin"
)

type MatchReportResponse struct {
	JadwalPertandingan   string `gorm:"column:jadwal_pertandingan" json:"jadwal_pertandingan"`
	TimHome              string `gorm:"column:tim_home" json:"tim_home"`
	TimAway              string `gorm:"column:tim_away" json:"tim_away"`
	SkorAkhir            string `gorm:"column:skor_akhir" json:"skor_akhir"`
	StatusAkhir          string `gorm:"column:status_akhir" json:"status_akhir_pertandingan"`
	PencetakGolTerbanyak string `gorm:"column:pencetak_gol_terbanyak" json:"pemain_dengan_pencetak_gol_terbanyak"`
	AkumulasiWinHome     int    `gorm:"column:akumulasi_win_home" json:"akumulasi_total_kemenangan_tim_home"`
	AkumulasiWinAway     int    `gorm:"column:akumulasi_win_away" json:"akumulasi_total_kemenangan_tim_away"`
}

// GetMatchReports godoc
// @Summary Mengambil Laporan Hasil Pertandingan
// @Description Endpoint untuk mengambil rekapitulasi data hasil pertandingan lengkap dengan filter dan pagination
// @Tags Reports
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number"
// @Param limit query int false "Limit per page"
// @Param tim_home query string false "Filter berdasarkan nama tim home"
// @Param tim_away query string false "Filter berdasarkan nama tim away"
// @Param status_akhir query string false "Filter berdasarkan status akhir pertandingan (misal: Draw, Persija Menang)"
// @Success 200 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /reports/matches [get]
func GetMatchReports(c *gin.Context) {
	var reports []MatchReportResponse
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

	timHome := c.Query("tim_home")
	timAway := c.Query("tim_away")
	statusAkhir := c.Query("status_akhir")

	query := config.DB.Table("vw_match_reports")

	if timHome != "" {
		query = query.Where("tim_home LIKE ?", "%"+timHome+"%")
	}
	if timAway != "" {
		query = query.Where("tim_away LIKE ?", "%"+timAway+"%")
	}
	if statusAkhir != "" {
		query = query.Where("status_akhir LIKE ?", "%"+statusAkhir+"%")
	}

	if err := query.Count(&totalData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "0",
			"error":  "Gagal menghitung total data report",
		})
		return
	}

	if err := query.Limit(limit).Offset(offset).Find(&reports).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "0",
			"error":  "Gagal menghasilkan data report: " + err.Error(),
		})
		return
	}

	totalPages := int((totalData + int64(limit) - 1) / int64(limit))

	c.JSON(http.StatusOK, gin.H{
		"status":  "1",
		"message": "Berhasil memuat data report pertandingan",
		"data":    reports,
		"meta": gin.H{
			"total_data":     totalData,
			"total_pages":    totalPages,
			"current_page":   page,
			"limit_per_page": limit,
		},
	})
}
