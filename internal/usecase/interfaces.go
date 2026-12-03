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

type MovieUseCase interface {
	LoadMovies(ctx context.Context, from, to int) (domain.LoadResult, error)
	GetLastMovie(ctx context.Context) (domain.Movie, error)
}
