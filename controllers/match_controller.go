package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mtaupiq/ayo-technical-test-backend/config"
	"github.com/mtaupiq/ayo-technical-test-backend/models"
	"github.com/mtaupiq/ayo-technical-test-backend/repositories"
	"github.com/mtaupiq/ayo-technical-test-backend/utils"
)

type MatchController struct {
	repo       repositories.MatchRepository
	teamRepo   repositories.TeamRepository
	playerRepo repositories.PlayerRepository
}

func NewMatchController(repo repositories.MatchRepository, teamRepo repositories.TeamRepository, playerRepo repositories.PlayerRepository) *MatchController {
	return &MatchController{repo: repo, teamRepo: teamRepo, playerRepo: playerRepo}
}

type MatchInput struct {
	HomeTeamID   uuid.UUID `json:"home_team_id" binding:"required"`
	AwayTeamID   uuid.UUID `json:"away_team_id" binding:"required"`
	MatchDateStr string    `json:"match_date" binding:"required,datetime=2006-01-02"` // YYYY-MM-DD
	MatchTime    string    `json:"match_time" binding:"required"`                     // HH:MM
}

type GoalInput struct {
	PlayerID uuid.UUID `json:"player_id" binding:"required"`
	Minute   int       `json:"minute" binding:"required,gte=1,lte=120"`
}

type ReportMatchInput struct {
	HomeScore int         `json:"home_score" binding:"gte=0"`
	AwayScore int         `json:"away_score" binding:"gte=0"`
	Goals     []GoalInput `json:"goals" binding:"dive"`
}

// @Summary Get all matches
// @Description Get a list of all matches
// @Tags Matches
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /matches [get]
func (c *MatchController) FindAll(ctx *gin.Context) {
	matches, err := c.repo.FindAll()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": matches})
}

// @Summary Create a new match
// @Description Schedule a new match between two teams
// @Tags Matches
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body MatchInput true "Match info"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /matches [post]
func (c *MatchController) Create(ctx *gin.Context) {
	var input MatchInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"errors": utils.FormatValidationError(err)})
		return
	}

	if input.HomeTeamID == input.AwayTeamID {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Home and Away teams must be different"})
		return
	}

	_, err := c.teamRepo.FindByID(input.HomeTeamID.String())
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Home team not found"})
		return
	}
	_, err = c.teamRepo.FindByID(input.AwayTeamID.String())
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Away team not found"})
		return
	}

	matchDate, err := time.Parse("2006-01-02", input.MatchDateStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format. Use YYYY-MM-DD"})
		return
	}

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if matchDate.Before(today) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Match date cannot be in the past"})
		return
	}

	hasSchedule, err := c.repo.CheckTeamSchedule(input.HomeTeamID, input.AwayTeamID, matchDate, input.MatchTime)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check team schedules"})
		return
	}
	if hasSchedule {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "One or both teams already have a match scheduled at this date and time"})
		return
	}

	match := &models.Match{
		HomeTeamID: input.HomeTeamID,
		AwayTeamID: input.AwayTeamID,
		MatchDate:  matchDate,
		MatchTime:  input.MatchTime,
		Status:     models.StatusUpcomingMatch,
	}

	if err := c.repo.Create(match); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"data": match})
}

// @Summary Report match result
// @Description Report the result of a match and its goals
// @Tags Matches
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Match ID"
// @Param request body ReportMatchInput true "Match report info"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /matches/{id}/report [post]
func (c *MatchController) ReportMatch(ctx *gin.Context) {
	id := ctx.Param("id")

	match, err := c.repo.FindByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Match not found"})
		return
	}

	if match.IsFinished {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Match has already been reported"})
		return
	}

	var input ReportMatchInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"errors": utils.FormatValidationError(err)})
		return
	}

	var status models.MatchStatus
	if input.HomeScore > input.AwayScore {
		status = models.StatusHomeWin
	} else if input.AwayScore > input.HomeScore {
		status = models.StatusAwayWin
	} else {
		status = models.StatusDraw
	}

	if len(input.Goals) != input.HomeScore+input.AwayScore {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Total goals in input must match total score"})
		return
	}

	tx := config.DB.Begin()
	txRepo := c.repo.WithTx(tx)

	match.IsFinished = true
	match.HomeScore = input.HomeScore
	match.AwayScore = input.AwayScore
	match.Status = status

	if err := txRepo.Update(match); err != nil {
		tx.Rollback()
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update match result"})
		return
	}

	homeGoalsCount := 0
	awayGoalsCount := 0

	for _, g := range input.Goals {
		player, err := c.playerRepo.FindByID(g.PlayerID.String())
		if err != nil {
			tx.Rollback()
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Player not found ID: " + g.PlayerID.String()})
			return
		}

		switch player.TeamID {
		case match.HomeTeamID:
			homeGoalsCount++
		case match.AwayTeamID:
			awayGoalsCount++
		default:
			tx.Rollback()
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Player does not belong to home or away team ID: " + g.PlayerID.String()})
			return
		}

		goal := &models.Goal{
			MatchID:  match.ID,
			PlayerID: g.PlayerID,
			Minute:   g.Minute,
		}
		if err := txRepo.CreateGoal(goal); err != nil {
			tx.Rollback()
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create goal record"})
			return
		}
	}

	if homeGoalsCount != input.HomeScore || awayGoalsCount != input.AwayScore {
		tx.Rollback()
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Number of goals mapped to players per team does not match the reported team score"})
		return
	}

	tx.Commit()

	ctx.JSON(http.StatusOK, gin.H{"message": "Match result reported successfully"})
}
