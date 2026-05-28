package repositories

import (
	"errors"

	"github.com/mtaupiq/ayo-technical-test-backend/config"
	"github.com/mtaupiq/ayo-technical-test-backend/models"
	"gorm.io/gorm"
)

type PlayerRepository interface {
	FindAll(teamID string) ([]models.Player, error)
	FindByID(id string) (*models.Player, error)
	Create(player *models.Player) error
	Update(player *models.Player) error
	Delete(id string) error
	CheckJerseyNumberExists(teamID string, jerseyNumber int, excludePlayerID string) (bool, error)
}

type playerRepository struct{}

func NewPlayerRepository() PlayerRepository {
	return &playerRepository{}
}

func (r *playerRepository) FindAll(teamID string) ([]models.Player, error) {
	var players []models.Player
	query := config.DB
	if teamID != "" {
		query = query.Where("team_id = ?", teamID)
	}
	err := query.Find(&players).Error
	return players, err
}

func (r *playerRepository) FindByID(id string) (*models.Player, error) {
	var player models.Player
	err := config.DB.Where("id = ?", id).First(&player).Error
	if err != nil {
		return nil, err
	}
	return &player, nil
}

func (r *playerRepository) Create(player *models.Player) error {
	return config.DB.Create(player).Error
}

func (r *playerRepository) Update(player *models.Player) error {
	return config.DB.Save(player).Error
}

func (r *playerRepository) Delete(id string) error {
	return config.DB.Where("id = ?", id).Delete(&models.Player{}).Error
}

func (r *playerRepository) CheckJerseyNumberExists(teamID string, jerseyNumber int, excludePlayerID string) (bool, error) {
	var player models.Player
	query := config.DB.Where("team_id = ? AND jersey_number = ?", teamID, jerseyNumber)
	if excludePlayerID != "" {
		query = query.Where("id != ?", excludePlayerID)
	}
	err := query.First(&player).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
