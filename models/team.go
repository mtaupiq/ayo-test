package models

type Team struct {
	BaseModel
	Name        string `gorm:"not null" json:"name"`
	Logo        string `json:"logo"`
	FoundedYear int    `json:"founded_year"`
	BaseAddress string `json:"base_address"`
	BaseCity    string `json:"base_city"`

	Players []Player `gorm:"foreignKey:TeamID" json:"-"`
}
