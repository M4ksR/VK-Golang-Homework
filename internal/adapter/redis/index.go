package redis

import (
	"M4ksR/VK-Golang-Homework.git/internal/domain"
	"M4ksR/VK-Golang-Homework.git/internal/usecase"
	"context"
	"encoding/json"
	"errors"
	rdb "github.com/redis/go-redis/v9"
	"strconv"
	"time"
)

type Index struct {
	client *rdb.Client
}

func NewIndex(client *rdb.Client) *Index { return &Index{client: client} }
func (i *Index) Rebuild(ctx context.Context, movies []domain.Movie) error {
	keys := []string{}
	for _, pattern := range []string{"movies:index:*", "movies:cache:*"} {
		var cursor uint64
		for {
			batch, next, err := i.client.Scan(ctx, cursor, pattern, 1000).Result()
			if err != nil {
				return err
			}
			keys = append(keys, batch...)
			cursor = next
			if cursor == 0 {
				break
			}
		}
	}
	pipe := i.client.TxPipeline()
	if len(keys) > 0 {
		pipe.Del(ctx, keys...)
	}
	for _, m := range movies {
		words := usecase.Words(m.Title + " " + m.Director)
		for _, word := range words {
			pipe.SAdd(ctx, "movies:index:"+word, m.ID)
		}
	}
	_, err := pipe.Exec(ctx)
	return err
}

func (i *Index) FindIDs(ctx context.Context, words []string) ([]int, error) {
	if len(words) == 0 {
		return []int{}, nil
	}
	keys := []string{}
	for _, word := range words {
		keys = append(keys, "movies:index:"+word)
	}
	values, err := i.client.SInter(ctx, keys...).Result()
	if err != nil {
		return nil, err
	}
	ids := []int{}
	for _, value := range values {
		id, err := strconv.Atoi(value)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func (i *Index) GetCache(ctx context.Context, q string) ([]domain.Movie, bool, error) {
	data, err := i.client.Get(ctx, "movies:cache:"+q).Bytes()
	if errors.Is(err, rdb.Nil) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	var movies []domain.Movie
	err = json.Unmarshal(data, &movies)
	if err != nil {
		return nil, false, err
	}
	return movies, true, nil
}

func (i *Index) SetCache(ctx context.Context, q string, movies []domain.Movie) error {
	data, err := json.Marshal(movies)
	if err != nil {
		return err
	}
	return i.client.Set(ctx, "movies:cache:"+q, data, time.Hour).Err()
}
