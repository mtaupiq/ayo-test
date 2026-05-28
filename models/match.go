package models

import (
	"time"

	"github.com/google/uuid"
)

type MatchStatus string

const (
	StatusUpcomingMatch MatchStatus = "UPCOMING"
	StatusHomeWin       MatchStatus = "HOME_WIN"
	StatusAwayWin       MatchStatus = "AWAY_WIN"
	StatusDraw          MatchStatus = "DRAW"
)

type Match struct {
	BaseModel
	MatchDate  time.Time `json:"match_date"`
	MatchTime  string    `json:"match_time"`
	HomeTeamID uuid.UUID `gorm:"type:uuid;not null" json:"home_team_id"`
	AwayTeamID uuid.UUID `gorm:"type:uuid;not null" json:"away_team_id"`

	IsFinished bool        `gorm:"default:false" json:"is_finished"`
	HomeScore  int         `gorm:"default:0" json:"home_score"`
	AwayScore  int         `gorm:"default:0" json:"away_score"`
	Status     MatchStatus `gorm:"default:'UPCOMING'" json:"status"`

	HomeTeam Team `gorm:"foreignKey:HomeTeamID" json:"-"`
	AwayTeam Team `gorm:"foreignKey:AwayTeamID" json:"-"`
}
