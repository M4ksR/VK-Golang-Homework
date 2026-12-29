package main

import (
	pb "M4ksR/VK-Golang-Homework.git/gen/moviesv1"
	"M4ksR/VK-Golang-Homework.git/internal/adapter/postgres"
	redisindex "M4ksR/VK-Golang-Homework.git/internal/adapter/redis"
	"M4ksR/VK-Golang-Homework.git/internal/adapter/stand"
	"M4ksR/VK-Golang-Homework.git/internal/config"
	"M4ksR/VK-Golang-Homework.git/internal/handler/grpcapi"
	"M4ksR/VK-Golang-Homework.git/internal/handler/httpapi"
	"M4ksR/VK-Golang-Homework.git/internal/usecase"
	"context"
	"database/sql"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"log"
	"net"
	"net/http"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()
	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	repository := postgres.NewRepository(db)
	err = repository.Migrate(ctx)
	if err != nil {
		log.Fatal(err)
	}
	client := stand.NewClient(cfg.MovieBaseURL)
	redisClient := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	defer redisClient.Close()
	index := redisindex.NewIndex(redisClient)
	movieService := usecase.NewService(client, repository, index)
	err = movieService.Sync(ctx)
	if err != nil {
		log.Fatal(err)
	}
	err = movieService.RebuildIndex(ctx)
	if err != nil {
		log.Fatal(err)
	}
	handler := httpapi.NewHandler(movieService)
	grpcServer := grpc.NewServer()
	pb.RegisterMovieServiceServer(grpcServer, grpcapi.NewServer(movieService))
	listener, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}
	go func() {
		err := grpcServer.Serve(listener)
		if err != nil {
			log.Fatal(err)
		}
	}()
	err = http.ListenAndServe(cfg.HTTPAddr, handler.Router())
	if err != nil {
		log.Fatal(err)
	}
}
