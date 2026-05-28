package models

import (
	"github.com/google/uuid"
)

type Goal struct {
	BaseModel
	MatchID  uuid.UUID `gorm:"type:uuid;not null" json:"match_id"`
	PlayerID uuid.UUID `gorm:"type:uuid;not null" json:"player_id"`
	Minute   int       `gorm:"not null" json:"minute"`

	Match  Match  `gorm:"foreignKey:MatchID" json:"-"`
	Player Player `gorm:"foreignKey:PlayerID" json:"-"`
}
