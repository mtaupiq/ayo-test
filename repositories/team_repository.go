package repositories

import (
	"github.com/mtaupiq/ayo-technical-test-backend/config"
	"github.com/mtaupiq/ayo-technical-test-backend/models"
)

type TeamRepository interface {
	FindAll() ([]models.Team, error)
	FindByID(id string) (*models.Team, error)
	Create(team *models.Team) error
	Update(team *models.Team) error
	Delete(id string) error
}

type teamRepository struct{}

func NewTeamRepository() TeamRepository {
	return &teamRepository{}
}

func (r *teamRepository) FindAll() ([]models.Team, error) {
	var teams []models.Team
	err := config.DB.Find(&teams).Error
	return teams, err
}

func (r *teamRepository) FindByID(id string) (*models.Team, error) {
	var team models.Team
	err := config.DB.Where("id = ?", id).First(&team).Error
	if err != nil {
		return nil, err
	}
	return &team, nil
}

func (r *teamRepository) Create(team *models.Team) error {
	return config.DB.Create(team).Error
}

func (r *teamRepository) Update(team *models.Team) error {
	return config.DB.Save(team).Error
}

func (r *teamRepository) Delete(id string) error {
	return config.DB.Where("id = ?", id).Delete(&models.Team{}).Error
}
