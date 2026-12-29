package usecase

import (
	"M4ksR/VK-Golang-Homework.git/internal/domain"
	"context"
)

type MovieProvider interface {
	GetMovie(ctx context.Context, id int) (domain.Movie, error)
}

type MovieRepository interface {
	GetMovie(ctx context.Context, id int) (domain.Movie, error)
	GetLastMovie(ctx context.Context) (domain.Movie, error)
	GetMovies(ctx context.Context, from, to int) ([]domain.Movie, error)
	SaveMovie(ctx context.Context, m domain.Movie) error
	AllMovies(ctx context.Context) ([]domain.Movie, error)
	MoviesByIDs(ctx context.Context, ids []int) ([]domain.Movie, error)
}

type MovieIndex interface {
	Rebuild(ctx context.Context, movies []domain.Movie) error
	FindIDs(ctx context.Context, words []string) ([]int, error)
	GetCache(ctx context.Context, q string) ([]domain.Movie, bool, error)
	SetCache(ctx context.Context, q string, movies []domain.Movie) error
}

type MovieUseCase interface {
	Search(ctx context.Context, q string) ([]domain.Movie, error)
	LoadMovies(ctx context.Context, from, to int) (domain.LoadResult, error)
	GetLastMovie(ctx context.Context) (domain.Movie, error)
}
