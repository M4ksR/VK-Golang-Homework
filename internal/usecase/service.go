package usecase

import (
	"M4ksR/VK-Golang-Homework.git/internal/domain"
	"context"
	"errors"
	"fmt"
)

type Service struct {
	provider   MovieProvider
	repository MovieRepository
	index      MovieIndex
}

func NewService(provider MovieProvider, repository MovieRepository, index MovieIndex) *Service {
	return &Service{provider: provider, repository: repository, index: index}
}

func (s *Service) findBounds(ctx context.Context) (int, int, error) {
	currID, prevID := 1, 0
	for {
		_, err := s.provider.GetMovie(ctx, currID)
		if err != nil {
			if errors.Is(err, domain.ErrMovieNotFound) {
				return prevID, currID, nil
			}
			return 0, 0, err
		}
		prevID = currID
		currID *= 2
	}
}

func (s *Service) findLastID(ctx context.Context, left, right int) (int, error) {
	for right-left > 1 {
		mid := left + (right-left)/2
		_, err := s.provider.GetMovie(ctx, mid)
		if err != nil {
			if errors.Is(err, domain.ErrMovieNotFound) {
				right = mid
			} else {
				return 0, err
			}
		} else {
			left = mid
		}
	}
	return left, nil
}

func (s *Service) Sync(ctx context.Context) error {
	low, high, err := s.findBounds(ctx)
	if err != nil {
		return err
	}
	lastID, err := s.findLastID(ctx, low, high)
	if err != nil {
		return err
	}
	for id := 1; id <= lastID; id++ {
		_, err := s.repository.GetMovie(ctx, id)
		if err == nil {
			continue
		}
		if !errors.Is(err, domain.ErrMovieNotFound) {
			return err
		}
		m, err := s.provider.GetMovie(ctx, id)
		if errors.Is(err, domain.ErrMovieNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		err = s.repository.SaveMovie(ctx, m)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) GetLastMovie(ctx context.Context) (domain.Movie, error) {
	return s.repository.GetLastMovie(ctx)
}

func (s *Service) LoadMovies(ctx context.Context, from, to int) (domain.LoadResult, error) {
	if from < 1 || from > to {
		return domain.LoadResult{}, fmt.Errorf("Неверный диапазон: from=%d, to=%d: %w", from, to, domain.ErrInvalidRange)
	}
	movies, err := s.repository.GetMovies(ctx, from, to)
	if err != nil {
		return domain.LoadResult{}, err
	}
	result := domain.LoadResult{Movies: movies}
	ids := map[int]bool{}
	for _, m := range movies {
		ids[m.ID] = true
	}
	for id := from; ; id++ {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		if !ids[id] {
			result.Failures = append(result.Failures, domain.LoadFailure{ID: id, Message: domain.ErrMovieNotFound.Error()})
		}
		if id == to {
			break
		}
	}
	return result, nil
}
