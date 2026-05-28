package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mtaupiq/ayo-technical-test-backend/models"
	"github.com/mtaupiq/ayo-technical-test-backend/repositories"
	"github.com/mtaupiq/ayo-technical-test-backend/utils"
)

type TeamController struct {
	repo repositories.TeamRepository
}

func NewTeamController(repo repositories.TeamRepository) *TeamController {
	return &TeamController{repo: repo}
}

type TeamInput struct {
	Name        string `json:"name" binding:"required,min=2"`
	Logo        string `json:"logo"`
	FoundedYear int    `json:"founded_year" binding:"omitempty,gte=1800,lte=2100"`
	BaseAddress string `json:"base_address"`
	BaseCity    string `json:"base_city"`
}

// @Summary Get all teams
// @Description Get a list of all football teams
// @Tags Teams
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /teams [get]
func (c *TeamController) FindAll(ctx *gin.Context) {
	teams, err := c.repo.FindAll()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": teams})
}

// @Summary Get a team by ID
// @Description Get a team by its UUID
// @Tags Teams
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Team ID"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /teams/{id} [get]
func (c *TeamController) FindByID(ctx *gin.Context) {
	id := ctx.Param("id")

	team, err := c.repo.FindByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Team not found"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": team})
}

// @Summary Create a new team
// @Description Create a new football team
// @Tags Teams
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body TeamInput true "Team info"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /teams [post]
func (c *TeamController) Create(ctx *gin.Context) {
	var input TeamInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"errors": utils.FormatValidationError(err)})
		return
	}

	team := &models.Team{
		Name:        input.Name,
		Logo:        input.Logo,
		FoundedYear: input.FoundedYear,
		BaseAddress: input.BaseAddress,
		BaseCity:    input.BaseCity,
	}

	if err := c.repo.Create(team); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"data": team})
}

// @Summary Update an existing team
// @Description Update team info by UUID
// @Tags Teams
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Team ID"
// @Param request body TeamInput true "Team info"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /teams/{id} [put]
func (c *TeamController) Update(ctx *gin.Context) {
	id := ctx.Param("id")

	team, err := c.repo.FindByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Team not found"})
		return
	}

	var input TeamInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"errors": utils.FormatValidationError(err)})
		return
	}

	team.Name = input.Name
	team.Logo = input.Logo
	team.FoundedYear = input.FoundedYear
	team.BaseAddress = input.BaseAddress
	team.BaseCity = input.BaseCity

	if err := c.repo.Update(team); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": team})
}

// @Summary Delete a team
// @Description Delete a team by UUID
// @Tags Teams
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Team ID"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /teams/{id} [delete]
func (c *TeamController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")

	_, err := c.repo.FindByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Team not found"})
		return
	}

	if err := c.repo.Delete(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Team deleted successfully"})
}
