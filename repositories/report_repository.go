package repositories

import (
	"time"

	"github.com/google/uuid"
	"github.com/mtaupiq/ayo-technical-test-backend/config"
	"github.com/mtaupiq/ayo-technical-test-backend/models"
)

type ReportRepository interface {
	GetFinishedMatches() ([]models.Match, error)
	GetMatchTopScorer(matchID uuid.UUID) (string, int)
	GetTeamAccumulatedWins(teamID uuid.UUID, matchDate time.Time) int64
}

type reportRepository struct{}

func NewReportRepository() ReportRepository {
	return &reportRepository{}
}

func (r *reportRepository) GetFinishedMatches() ([]models.Match, error) {
	var matches []models.Match
	err := config.DB.Preload("HomeTeam").Preload("AwayTeam").
		Where("is_finished = ?", true).
		Order("match_date ASC, match_time ASC").
		Find(&matches).Error
	return matches, err
}

func (r *reportRepository) GetMatchTopScorer(matchID uuid.UUID) (string, int) {
	type Scorer struct {
		Name  string
		Count int
	}
	var scorer Scorer
	config.DB.Table("goals").
		Select("players.name, count(*) as count").
		Joins("join players on players.id = goals.player_id").
		Where("goals.match_id = ? AND goals.deleted_at IS NULL", matchID).
		Group("goals.player_id, players.name").
		Order("count DESC").
		Limit(1).
		Scan(&scorer)

	return scorer.Name, scorer.Count
}

func (r *reportRepository) GetTeamAccumulatedWins(teamID uuid.UUID, matchDate time.Time) int64 {
	var wins int64
	config.DB.Model(&models.Match{}).
		Where("home_team_id = ? AND status = ? AND match_date <= ? AND is_finished = ?", teamID, models.StatusHomeWin, matchDate, true).
		Or("away_team_id = ? AND status = ? AND match_date <= ? AND is_finished = ?", teamID, models.StatusAwayWin, matchDate, true).
		Count(&wins)
	return wins
}
