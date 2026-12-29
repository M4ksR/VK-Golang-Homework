package stand

import (
	"M4ksR/VK-Golang-Homework.git/internal/domain"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), httpClient: &http.Client{}}
}

func (c *Client) GetMovie(ctx context.Context, id int) (domain.Movie, error) {
	link := fmt.Sprintf("%s/%d/info.0.json", c.baseURL, id)

	reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, "GET", link, nil)
	if err != nil {
		return domain.Movie{}, fmt.Errorf("Для фильма %d, создание запроса: %w", id, err)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return domain.Movie{}, fmt.Errorf("Для фильма %d, ошибка запроса: %w", id, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return domain.Movie{}, fmt.Errorf("Для фильма %d: %w", id, domain.ErrMovieNotFound)
	}
	if resp.StatusCode != http.StatusOK {
		return domain.Movie{}, fmt.Errorf("Для фильма %d, HTTP статус: %d", id, resp.StatusCode)
	}
	var m domain.Movie
	err = json.NewDecoder(resp.Body).Decode(&m)
	if err != nil {
		return domain.Movie{}, fmt.Errorf("Для фильма %d, ошибка json: %w", id, err)
	}
	return m, nil
}
