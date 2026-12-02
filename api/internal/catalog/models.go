package catalog

import "time"

type Genre struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Name string `gorm:"uniqueIndex;not null" json:"name"`
}

type Movie struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Slug        string    `gorm:"uniqueIndex;not null" json:"slug"`
	Title       string    `gorm:"not null" json:"title"`
	Overview    string    `gorm:"not null" json:"overview"`
	PosterURL   string    `gorm:"not null" json:"posterUrl"`
	BackdropURL string    `gorm:"not null" json:"backdropUrl"`
	ReleaseYear int       `gorm:"not null;index" json:"releaseYear"`
	Rating      float64   `gorm:"not null;index" json:"rating"`
	Genres      []Genre   `gorm:"many2many:movie_genres;" json:"genres"`
	CreatedAt   time.Time `json:"-"`
	UpdatedAt   time.Time `json:"-"`
}
