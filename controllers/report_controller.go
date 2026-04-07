package controllers

import (
	"net/http"

	"xyz_api/config"

	"github.com/gin-gonic/gin"
)

type MatchReportResponse struct {
	JadwalPertandingan   string `json:"jadwal_pertandingan"`
	TimHome              string `json:"tim_home"`
	TimAway              string `json:"tim_away"`
	SkorAkhir            string `json:"skor_akhir"`
	StatusAkhir          string `json:"status_akhir_pertandingan"`
	PencetakGolTerbanyak string `json:"pemain_dengan_pencetak_gol_terbanyak"`
	AkumulasiWinHome     int    `json:"akumulasi_total_kemenangan_tim_home"`
	AkumulasiWinAway     int    `json:"akumulasi_total_kemenangan_tim_away"`
}

func GetMatchReports(c *gin.Context) {
	var reports []MatchReportResponse

	query := `
		SELECT 
			CONCAT(m.match_date, ' ', m.match_time) AS jadwal_pertandingan,
			th.name AS tim_home,
			ta.name AS tim_away,
			CONCAT(m.home_score, ' - ', m.away_score) AS skor_akhir,
			
			-- Logika Penentuan Status Pemenang
			CASE 
				WHEN m.home_score > m.away_score THEN CONCAT(th.name, ' Menang')
				WHEN m.home_score < m.away_score THEN CONCAT(ta.name, ' Menang')
				ELSE 'Draw'
			END AS status_akhir,
			
			-- Subquery: Pemain pencetak gol terbanyak di pertandingan ini
			IFNULL((
				SELECT p.name 
				FROM goals g 
				JOIN players p ON g.player_id = p.id 
				WHERE g.match_id = m.id 
				GROUP BY p.id 
				ORDER BY COUNT(g.id) DESC 
				LIMIT 1
			), 'Tidak ada gol') AS pencetak_gol_terbanyak,
			
			-- Subquery: Akumulasi kemenangan Tim Home sampai match ini
			(
				SELECT COUNT(m2.id) 
				FROM matches m2 
				WHERE (
						(m2.home_team_id = m.home_team_id AND m2.home_score > m2.away_score) 
						OR 
						(m2.away_team_id = m.home_team_id AND m2.away_score > m2.home_score)
					  )
				  AND m2.match_date <= m.match_date 
				  AND m2.status = 'Selesai'
				  AND m2.deleted_at IS NULL
			) AS akumulasi_win_home,
			
			-- Subquery: Akumulasi kemenangan Tim Away sampai match ini
			(
				SELECT COUNT(m3.id) 
				FROM matches m3 
				WHERE (
						(m3.home_team_id = m.away_team_id AND m3.home_score > m3.away_score) 
						OR 
						(m3.away_team_id = m.away_team_id AND m3.away_score > m3.home_score)
					  )
				  AND m3.match_date <= m.match_date 
				  AND m3.status = 'Selesai'
				  AND m3.deleted_at IS NULL
			) AS akumulasi_win_away

		FROM matches m
		JOIN teams th ON m.home_team_id = th.id
		JOIN teams ta ON m.away_team_id = ta.id
		WHERE m.status = 'Selesai' AND m.deleted_at IS NULL
		ORDER BY m.match_date ASC, m.match_time ASC;
	`

	if err := config.DB.Raw(query).Scan(&reports).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "0", "error": "Gagal menghasilkan data report: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "1",
		"message": "Berhasil memuat data report pertandingan",
		"data":    reports,
	})
}
