package database

import (
	"errors"
	"fmt"
	"strings"

	"github.com/purity-siaka/movie-recommender/api/internal/catalog"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Open(dsn string) (*gorm.DB, error) {
	if strings.TrimSpace(dsn) == "" {
		return nil, errors.New("DATABASE_URL is required")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("open PostgreSQL connection: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get PostgreSQL connection pool: %w", err)
	}
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("ping PostgreSQL: %w", err)
	}
	return db, nil
}

func MigrateAndSeed(db *gorm.DB) error {
	if err := db.AutoMigrate(&catalog.Genre{}, &catalog.Movie{}); err != nil {
		return fmt.Errorf("migrate catalog schema: %w", err)
	}

	for _, movie := range starterMovies {
		genres := make([]catalog.Genre, 0, len(movie.Genres))
		for _, name := range movie.Genres {
			genre := catalog.Genre{Name: name}
			if err := db.Where(catalog.Genre{Name: name}).FirstOrCreate(&genre).Error; err != nil {
				return fmt.Errorf("create genre %q: %w", name, err)
			}
			genres = append(genres, genre)
		}

		record := catalog.Movie{
			Slug:        movie.Slug,
			Title:       movie.Title,
			Overview:    movie.Overview,
			PosterURL:   movie.PosterURL,
			BackdropURL: movie.BackdropURL,
			ReleaseYear: movie.ReleaseYear,
			Rating:      movie.Rating,
		}
		if err := db.Where(catalog.Movie{Slug: movie.Slug}).FirstOrCreate(&record).Error; err != nil {
			return fmt.Errorf("create movie %q: %w", movie.Title, err)
		}
		if err := db.Model(&record).Association("Genres").Replace(&genres); err != nil {
			return fmt.Errorf("associate genres for %q: %w", movie.Title, err)
		}
	}
	return nil
}

type starterMovie struct {
	Slug, Title, Overview, PosterURL, BackdropURL string
	ReleaseYear                                   int
	Rating                                        float64
	Genres                                        []string
}

var starterMovies = []starterMovie{
	{
		Slug: "the-last-light", Title: "The Last Light", Overview: "A lighthouse keeper discovers a signal from a ship that vanished decades ago, and the storm is bringing it back.", PosterURL: "https://images.unsplash.com/photo-1500530855697-b586d89ba3ee?auto=format&fit=crop&w=700&q=85", BackdropURL: "https://images.unsplash.com/photo-1518837695005-2083093ee35b?auto=format&fit=crop&w=1800&q=85", ReleaseYear: 2024, Rating: 8.7, Genres: []string{"Mystery", "Drama", "Thriller"},
	},
	{
		Slug: "neon-afterglow", Title: "Neon Afterglow", Overview: "In a city that never sleeps, a late-night radio host follows a voice that knows more about her past than she does.", PosterURL: "https://images.unsplash.com/photo-1519608487953-e999c86e7455?auto=format&fit=crop&w=700&q=85", BackdropURL: "https://images.unsplash.com/photo-1519608487953-e999c86e7455?auto=format&fit=crop&w=1800&q=85", ReleaseYear: 2023, Rating: 8.3, Genres: []string{"Sci-Fi", "Mystery", "Drama"},
	},
	{
		Slug: "wild-meridian", Title: "Wild Meridian", Overview: "Two estranged siblings cross an untamed frontier to return a stolen map to the community that made it.", PosterURL: "https://images.unsplash.com/photo-1473448912268-2022ce9509d8?auto=format&fit=crop&w=700&q=85", BackdropURL: "https://images.unsplash.com/photo-1473448912268-2022ce9509d8?auto=format&fit=crop&w=1800&q=85", ReleaseYear: 2022, Rating: 8.1, Genres: []string{"Adventure", "Drama"},
	},
	{
		Slug: "orbit-zero", Title: "Orbit Zero", Overview: "A small crew on a routine station repair receives a message that should have taken another hundred years to arrive.", PosterURL: "https://images.unsplash.com/photo-1446776811953-b23d57bd21aa?auto=format&fit=crop&w=700&q=85", BackdropURL: "https://images.unsplash.com/photo-1446776811953-b23d57bd21aa?auto=format&fit=crop&w=1800&q=85", ReleaseYear: 2025, Rating: 8.5, Genres: []string{"Sci-Fi", "Adventure", "Thriller"},
	},
	{
		Slug: "summer-on-repeat", Title: "Summer on Repeat", Overview: "A meticulous music teacher and a free-spirited chef keep meeting on the same perfect summer afternoon.", PosterURL: "https://images.unsplash.com/photo-1470252649378-9c29740c9fa8?auto=format&fit=crop&w=700&q=85", BackdropURL: "https://images.unsplash.com/photo-1470252649378-9c29740c9fa8?auto=format&fit=crop&w=1800&q=85", ReleaseYear: 2024, Rating: 7.9, Genres: []string{"Romance", "Comedy"},
	},
	{
		Slug: "the-quiet-archive", Title: "The Quiet Archive", Overview: "An archivist cataloging a forgotten collection uncovers a mystery that reshapes the history of her hometown.", PosterURL: "https://images.unsplash.com/photo-1507842217343-583bb7270b66?auto=format&fit=crop&w=700&q=85", BackdropURL: "https://images.unsplash.com/photo-1507842217343-583bb7270b66?auto=format&fit=crop&w=1800&q=85", ReleaseYear: 2021, Rating: 8.0, Genres: []string{"Mystery", "Drama"},
	},
	{
		Slug: "paper-planets", Title: "Paper Planets", Overview: "A young inventor turns a box of letters into an ambitious journey across the neighborhoods of her city.", PosterURL: "https://images.unsplash.com/photo-1470770841072-f978cf4d019e?auto=format&fit=crop&w=700&q=85", BackdropURL: "https://images.unsplash.com/photo-1470770841072-f978cf4d019e?auto=format&fit=crop&w=1800&q=85", ReleaseYear: 2023, Rating: 7.8, Genres: []string{"Family", "Adventure", "Comedy"},
	},
	{
		Slug: "blackwater-run", Title: "Blackwater Run", Overview: "A paramedic racing across a flooded region realizes the emergency calls are all leading to the same address.", PosterURL: "https://images.unsplash.com/photo-1500534623283-312aade485b7?auto=format&fit=crop&w=700&q=85", BackdropURL: "https://images.unsplash.com/photo-1500534623283-312aade485b7?auto=format&fit=crop&w=1800&q=85", ReleaseYear: 2022, Rating: 7.7, Genres: []string{"Action", "Thriller"},
	},
	{
		Slug: "blue-hour", Title: "Blue Hour", Overview: "A celebrated photographer returns home to teach a class and finds inspiration in the people she left behind.", PosterURL: "https://images.unsplash.com/photo-1472120435266-53107fd0c44a?auto=format&fit=crop&w=700&q=85", BackdropURL: "https://images.unsplash.com/photo-1472120435266-53107fd0c44a?auto=format&fit=crop&w=1800&q=85", ReleaseYear: 2020, Rating: 7.6, Genres: []string{"Drama", "Romance"},
	},
	{
		Slug: "one-more-take", Title: "One More Take", Overview: "An indie film crew's chaotic final day of shooting becomes the story they were trying to make all along.", PosterURL: "https://images.unsplash.com/photo-1485846234645-a62644f84728?auto=format&fit=crop&w=700&q=85", BackdropURL: "https://images.unsplash.com/photo-1485846234645-a62644f84728?auto=format&fit=crop&w=1800&q=85", ReleaseYear: 2024, Rating: 7.5, Genres: []string{"Comedy", "Drama"},
	},
	{
		Slug: "red-dust", Title: "Red Dust", Overview: "A pilot with one last cargo run discovers a hidden settlement beyond the edge of a terraformed desert.", PosterURL: "https://images.unsplash.com/photo-1509316785289-025f5b846b35?auto=format&fit=crop&w=700&q=85", BackdropURL: "https://images.unsplash.com/photo-1509316785289-025f5b846b35?auto=format&fit=crop&w=1800&q=85", ReleaseYear: 2025, Rating: 8.2, Genres: []string{"Sci-Fi", "Action", "Adventure"},
	},
	{
		Slug: "little-kingdom", Title: "Little Kingdom", Overview: "A resourceful kid and a retired gardener rally their neighbors to save the last green space on the block.", PosterURL: "https://images.unsplash.com/photo-1441974231531-c6227db76b6e?auto=format&fit=crop&w=700&q=85", BackdropURL: "https://images.unsplash.com/photo-1441974231531-c6227db76b6e?auto=format&fit=crop&w=1800&q=85", ReleaseYear: 2021, Rating: 7.9, Genres: []string{"Family", "Comedy", "Adventure"},
	},
}
