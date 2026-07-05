package models

import (
	"time"

	"gorm.io/gorm"
)

// MediaItem represents a movie or series in a user's list.
type MediaItem struct {
	ID        uint           `gorm:"primaryKey"                                  json:"id"`
	CreatedAt time.Time      `                                                   json:"created_at"`
	UpdatedAt time.Time      `                                                   json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index"                                       json:"-"`
	UserID    uint           `gorm:"not null;uniqueIndex:uq_user_imdb"           json:"user_id"`
	ImdbID    string         `gorm:"not null;size:20;uniqueIndex:uq_user_imdb"   json:"id_imdb"`
	Titulo    string         `gorm:"not null;size:500"                           json:"titulo"`
	Tipo      string         `gorm:"not null;size:10"                            json:"tipo"`
	PosterURL *string        `gorm:"type:text"                                   json:"poster_url"`
	Status    string         `gorm:"not null;default:pendiente;size:20"          json:"status"`
	Rating    *int           `gorm:"type:smallint"                               json:"rating"`
}
