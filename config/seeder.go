package config

import (
	"log"
	"xyz_api/models"

	"gorm.io/gorm"
)

func SeedAll(db *gorm.DB) {
	seedMatchStatuses(db)
	seedMatchReasonDeletes(db)

	seedTeamReasonDeletes(db)

	seedPlayerPositions(db)
	seedPlayerReasonDeletes(db)

	log.Println("Seeding selesai: Seluruh data master siap digunakan!")
}

func seedMatchStatuses(db *gorm.DB) {
	statuses := []models.MatchStatus{
		{ID: 1, Status: "Belum Mulai"},
		{ID: 2, Status: "Selesai"},
	}

	for _, s := range statuses {
		db.FirstOrCreate(&s, models.MatchStatus{ID: s.ID})
	}
}

func seedMatchReasonDeletes(db *gorm.DB) {
	reasons := []models.MatchReasonDelete{
		{ID: 1, Reason: "Cuaca Buruk (Hujan/Badai)"},
		{ID: 2, Reason: "Lapangan Maintenance"},
		{ID: 3, Reason: "Force Majeure / Bencana Alam"},
		{ID: 4, Reason: "Lain-lain"},
	}

	for _, r := range reasons {
		db.FirstOrCreate(&r, models.MatchReasonDelete{ID: r.ID})
	}
}

func seedTeamReasonDeletes(db *gorm.DB) {
	reasons := []models.TeamReasonDelete{
		{ID: 1, Reason: "Klub Bubar / Bangkrut"},
		{ID: 2, Reason: "Merger dengan Klub Lain"},
		{ID: 3, Reason: "Diskualifikasi Permanen"},
		{ID: 4, Reason: "Lain-lain"},
	}

	for _, r := range reasons {
		db.FirstOrCreate(&r, models.TeamReasonDelete{ID: r.ID})
	}
}

func seedPlayerPositions(db *gorm.DB) {
	positions := []models.PlayerPosition{
		{ID: 1, Position: "penyerang"},
		{ID: 2, Position: "gelandang"},
		{ID: 3, Position: "bertahan"},
		{ID: 4, Position: "penjaga gawang"},
	}

	for _, p := range positions {
		db.FirstOrCreate(&p, models.PlayerPosition{ID: p.ID})
	}
}

func seedPlayerReasonDeletes(db *gorm.DB) {
	reasons := []models.PlayerReasonDelete{
		{ID: 1, Reason: "Pindah Klub (Transfer)"},
		{ID: 2, Reason: "Pensiun"},
		{ID: 3, Reason: "Cedera Permanen / Panjang"},
		{ID: 4, Reason: "Pemutusan Kontrak / Indisipliner"},
		{ID: 5, Reason: "Lain-lain"},
	}

	for _, r := range reasons {
		db.FirstOrCreate(&r, models.PlayerReasonDelete{ID: r.ID})
	}
}
