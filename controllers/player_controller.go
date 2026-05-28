package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mtaupiq/ayo-technical-test-backend/models"
	"github.com/mtaupiq/ayo-technical-test-backend/repositories"
	"github.com/mtaupiq/ayo-technical-test-backend/utils"
)

type PlayerController struct {
	repo     repositories.PlayerRepository
	teamRepo repositories.TeamRepository
}

func NewPlayerController(repo repositories.PlayerRepository, teamRepo repositories.TeamRepository) *PlayerController {
	return &PlayerController{repo: repo, teamRepo: teamRepo}
}

type PlayerInput struct {
	TeamID       uuid.UUID             `json:"team_id" binding:"required"`
	Name         string                `json:"name" binding:"required,min=2"`
	Height       float64               `json:"height" binding:"omitempty,gt=0"`
	Weight       float64               `json:"weight" binding:"omitempty,gt=0"`
	Position     models.PlayerPosition `json:"position" binding:"required"`
	JerseyNumber int                   `json:"jersey_number" binding:"required,gte=0,lte=99"`
}

// @Summary Get all players
// @Description Get a list of all players, optionally filtered by team_id
// @Tags Players
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param team_id query string false "Team ID"
// @Success 200 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /players [get]
func (c *PlayerController) FindAll(ctx *gin.Context) {
	teamID := ctx.Query("team_id")

	players, err := c.repo.FindAll(teamID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": players})
}

// @Summary Get a player by ID
// @Description Get a player by its UUID
// @Tags Players
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Player ID"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /players/{id} [get]
func (c *PlayerController) FindByID(ctx *gin.Context) {
	id := ctx.Param("id")

	player, err := c.repo.FindByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Player not found"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": player})
}

// @Summary Create a new player
// @Description Create a new player for a team
// @Tags Players
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body PlayerInput true "Player info"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /players [post]
func (c *PlayerController) Create(ctx *gin.Context) {
	var input PlayerInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"errors": utils.FormatValidationError(err)})
		return
	}

	_, err := c.teamRepo.FindByID(input.TeamID.String())
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Team not found"})
		return
	}

	exists, err := c.repo.CheckJerseyNumberExists(input.TeamID.String(), input.JerseyNumber, "")
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if exists {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Jersey number already exists in this team"})
		return
	}

	player := &models.Player{
		TeamID:       input.TeamID,
		Name:         input.Name,
		Height:       input.Height,
		Weight:       input.Weight,
		Position:     input.Position,
		JerseyNumber: input.JerseyNumber,
	}

	if err := c.repo.Create(player); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"data": player})
}

// @Summary Update an existing player
// @Description Update player info by UUID
// @Tags Players
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Player ID"
// @Param request body PlayerInput true "Player info"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /players/{id} [put]
func (c *PlayerController) Update(ctx *gin.Context) {
	id := ctx.Param("id")

	player, err := c.repo.FindByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Player not found"})
		return
	}

	var input PlayerInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"errors": utils.FormatValidationError(err)})
		return
	}

	if player.TeamID != input.TeamID {
		_, err := c.teamRepo.FindByID(input.TeamID.String())
		if err != nil {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "Team not found"})
			return
		}
	}

	exists, err := c.repo.CheckJerseyNumberExists(input.TeamID.String(), input.JerseyNumber, player.ID.String())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if exists {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Jersey number already exists in this team"})
		return
	}

	player.TeamID = input.TeamID
	player.Name = input.Name
	player.Height = input.Height
	player.Weight = input.Weight
	player.Position = input.Position
	player.JerseyNumber = input.JerseyNumber

	if err := c.repo.Update(player); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": player})
}

// @Summary Delete a player
// @Description Delete a player by UUID
// @Tags Players
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Player ID"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /players/{id} [delete]
func (c *PlayerController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")

	_, err := c.repo.FindByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Player not found"})
		return
	}

	if err := c.repo.Delete(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Player deleted successfully"})
}
