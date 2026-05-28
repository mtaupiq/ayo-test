package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mtaupiq/ayo-technical-test-backend/repositories"
)

type ReportController struct {
	repo repositories.ReportRepository
}

func NewReportController(repo repositories.ReportRepository) *ReportController {
	return &ReportController{repo: repo}
}

type ReportResponse struct {
	MatchID             uuid.UUID `json:"match_id"`
	MatchDate           string    `json:"match_date"`
	MatchTime           string    `json:"match_time"`
	HomeTeam            string    `json:"home_team"`
	AwayTeam            string    `json:"away_team"`
	HomeScore           int       `json:"home_score"`
	AwayScore           int       `json:"away_score"`
	Status              string    `json:"status"`
	TopScorerName       string    `json:"top_scorer_name"`
	TopScorerGoals      int       `json:"top_scorer_goals"`
	HomeAccumulatedWins int       `json:"home_accumulated_wins"`
	AwayAccumulatedWins int       `json:"away_accumulated_wins"`
}

// @Summary Get match reports
// @Description Get comprehensive reports for all finished matches
// @Tags Reports
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /reports/matches [get]
func (c *ReportController) GetReports(ctx *gin.Context) {
	matches, err := c.repo.GetFinishedMatches()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch matches"})
		return
	}

	var reports []ReportResponse

	for _, match := range matches {
		scorerName, scorerGoals := c.repo.GetMatchTopScorer(match.ID)
		homeWins := c.repo.GetTeamAccumulatedWins(match.HomeTeamID, match.MatchDate)
		awayWins := c.repo.GetTeamAccumulatedWins(match.AwayTeamID, match.MatchDate)

		report := ReportResponse{
			MatchID:             match.ID,
			MatchDate:           match.MatchDate.Format("2006-01-02"),
			MatchTime:           match.MatchTime,
			HomeTeam:            match.HomeTeam.Name,
			AwayTeam:            match.AwayTeam.Name,
			HomeScore:           match.HomeScore,
			AwayScore:           match.AwayScore,
			Status:              string(match.Status),
			TopScorerName:       scorerName,
			TopScorerGoals:      scorerGoals,
			HomeAccumulatedWins: int(homeWins),
			AwayAccumulatedWins: int(awayWins),
		}
		reports = append(reports, report)
	}

	ctx.JSON(http.StatusOK, gin.H{"data": reports})
}
