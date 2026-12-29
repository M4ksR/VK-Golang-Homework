package usecase

import (
	"M4ksR/VK-Golang-Homework.git/internal/domain"
	"context"
	"strings"
	"unicode"
)

func Words(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

func (s *Service) RebuildIndex(ctx context.Context) error {
	movies, err := s.repository.AllMovies(ctx)
	if err != nil {
		return err
	}
	return s.index.Rebuild(ctx, movies)
}

func (s *Service) Search(ctx context.Context, q string) ([]domain.Movie, error) {
	q = strings.TrimSpace(q)
	if q == "" {
		return nil, domain.ErrEmptyQuery
	}
	movies, ok, err := s.index.GetCache(ctx, q)
	if err != nil {
		return nil, err
	}
	if ok {
		return movies, nil
	}
	words := Words(q)
	ids, err := s.index.FindIDs(ctx, words)
	if err != nil {
		return nil, err
	}
	movies = []domain.Movie{}
	if len(ids) > 0 {
		movies, err = s.repository.MoviesByIDs(ctx, ids)
		if err != nil {
			return nil, err
		}
	}
	if movies == nil {
		movies = []domain.Movie{}
	}
	err = s.index.SetCache(ctx, q, movies)
	if err != nil {
		return nil, err
	}
	return movies, nil
}
