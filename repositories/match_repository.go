package repositories

import (
	"time"

	"github.com/google/uuid"
	"github.com/mtaupiq/ayo-technical-test-backend/config"
	"github.com/mtaupiq/ayo-technical-test-backend/models"
	"gorm.io/gorm"
)

type MatchRepository interface {
	FindAll() ([]models.Match, error)
	FindByID(id string) (*models.Match, error)
	Create(match *models.Match) error
	Update(match *models.Match) error
	Delete(id string) error
	CreateGoal(goal *models.Goal) error
	CheckTeamSchedule(teamID1, teamID2 uuid.UUID, matchDate time.Time, matchTime string) (bool, error)
	WithTx(tx *gorm.DB) MatchRepository
}

type matchRepository struct {
	db *gorm.DB
}

func NewMatchRepository() MatchRepository {
	return &matchRepository{db: config.DB}
}

func (r *matchRepository) WithTx(tx *gorm.DB) MatchRepository {
	return &matchRepository{db: tx}
}

func (r *matchRepository) FindAll() ([]models.Match, error) {
	var matches []models.Match
	err := r.db.Preload("HomeTeam").Preload("AwayTeam").Find(&matches).Error
	return matches, err
}

func (r *matchRepository) FindByID(id string) (*models.Match, error) {
	var match models.Match
	err := r.db.Preload("HomeTeam").Preload("AwayTeam").Where("id = ?", id).First(&match).Error
	if err != nil {
		return nil, err
	}
	return &match, nil
}

func (r *matchRepository) Create(match *models.Match) error {
	return r.db.Create(match).Error
}

func (r *matchRepository) Update(match *models.Match) error {
	return r.db.Save(match).Error
}

func (r *matchRepository) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&models.Match{}).Error
}

func (r *matchRepository) CreateGoal(goal *models.Goal) error {
	return r.db.Create(goal).Error
}

func (r *matchRepository) CheckTeamSchedule(teamID1, teamID2 uuid.UUID, matchDate time.Time, matchTime string) (bool, error) {
	var count int64
	err := r.db.Model(&models.Match{}).
		Where("match_date = ? AND match_time = ? AND (home_team_id IN ? OR away_team_id IN ?)",
			matchDate, matchTime,
			[]uuid.UUID{teamID1, teamID2},
			[]uuid.UUID{teamID1, teamID2}).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
