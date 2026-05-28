package models

import (
	"github.com/google/uuid"
)

type PlayerPosition string

const (
	PositionPenyerang     PlayerPosition = "penyerang"
	PositionGelandang     PlayerPosition = "gelandang"
	PositionBertahan      PlayerPosition = "bertahan"
	PositionPenjagaGawang PlayerPosition = "penjaga gawang"
)

type Player struct {
	BaseModel
	TeamID       uuid.UUID      `gorm:"type:uuid;uniqueIndex:idx_team_jersey;not null" json:"team_id"`
	Name         string         `gorm:"not null" json:"name"`
	Height       float64        `json:"height"`
	Weight       float64        `json:"weight"`
	Position     PlayerPosition `json:"position"`
	JerseyNumber int            `gorm:"uniqueIndex:idx_team_jersey;not null" json:"jersey_number"`

	Team Team `gorm:"foreignKey:TeamID" json:"-"`
}
