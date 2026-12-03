package grpcapi

import (
	pb "M4ksR/VK-Golang-Homework.git/gen/moviesv1"
	"M4ksR/VK-Golang-Homework.git/internal/domain"
	"M4ksR/VK-Golang-Homework.git/internal/usecase"
	"context"
	"errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	pb.UnimplementedMovieServiceServer
	service usecase.MovieUseCase
}

func NewServer(s usecase.MovieUseCase) *Server {
	return &Server{service: s}
}

func (s *Server) GetLastMovie(ctx context.Context, req *pb.GetLastMovieRequest) (*pb.Movie, error) {
	m, err := s.service.GetLastMovie(ctx)
	if err != nil {
		return nil, grpcError(err)
	}
	return toProto(m), nil
}

func (s *Server) LoadMovies(ctx context.Context, req *pb.LoadMoviesRequest) (*pb.LoadMoviesResponse, error) {
	result, err := s.service.LoadMovies(ctx, int(req.GetFrom()), int(req.GetTo()))
	if err != nil {
		return nil, grpcError(err)
	}
	response := &pb.LoadMoviesResponse{}
	for _, movie := range result.Movies {
		response.Movies = append(response.Movies, toProto(movie))
	}
	for _, failure := range result.Failures {
		response.Failures = append(response.Failures, &pb.LoadFailure{Id: int64(failure.ID), Message: failure.Message})
	}
	return response, nil
}

func toProto(m domain.Movie) *pb.Movie {
	return &pb.Movie{Id: int64(m.ID), Title: m.Title, Year: int32(m.Year), Director: m.Director}
}

func grpcError(err error) error {
	switch {
	case errors.Is(err, domain.ErrNoMovies):
		return status.Error(codes.NotFound, "Фильмов нет")
	case errors.Is(err, domain.ErrInvalidRange):
		return status.Error(codes.InvalidArgument, "Неверный диапазон")
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "Контекст вызова отменен")
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "Истек deadline вызова")
	default:
		return status.Error(codes.Unavailable, err.Error())
	}
}
