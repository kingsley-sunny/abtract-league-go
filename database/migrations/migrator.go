package dbMigrator

import (
	"abstract-league/database"
	"abstract-league/models"
	"log"
)

func Migrate() {
	log.Println("Migrating database...")
	db := database.DB
	db.AutoMigrate(&models.League{}, &models.SeasonModel{}, &models.Team{}, &models.LeagueTeam{}, &models.LeagueFixturesModel{}, &models.LeagueStandingsModel{})
	log.Println("Database migrated successfully")
}
