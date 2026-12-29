package httpapi

import (
	"M4ksR/VK-Golang-Homework.git/internal/domain"
	"M4ksR/VK-Golang-Homework.git/internal/usecase"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

type Handler struct {
	service usecase.MovieUseCase
}

func NewHandler(s usecase.MovieUseCase) *Handler {
	return &Handler{service: s}
}

func (h *Handler) getLastMovie(w http.ResponseWriter, r *http.Request) {
	m, err := h.service.GetLastMovie(r.Context())
	if err != nil {
		if errors.Is(err, domain.ErrNoMovies) {
			http.Error(w, "Фильм не найден", http.StatusNotFound)
			return
		}
		http.Error(w, "Ошибка обращения к БД", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(m)
}

func (h *Handler) loadMovies(w http.ResponseWriter, r *http.Request) {
	fromString := r.URL.Query().Get("from")
	toString := r.URL.Query().Get("to")
	from, errFrom := strconv.Atoi(fromString)
	to, errTo := strconv.Atoi(toString)
	if errFrom != nil || errTo != nil {
		http.Error(w, "Некорректные параметры", http.StatusBadRequest)
		return
	}
	result, err := h.service.LoadMovies(r.Context(), from, to)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidRange) {
			http.Error(w, "Некорректные параметры", http.StatusBadRequest)
			return
		}
		http.Error(w, "Ошибка загрузки фильмов", http.StatusBadGateway)
		return
	}
	if result.Movies == nil {
		result.Movies = []domain.Movie{}
	}
	w.Header().Set("Content-Type", "application/json")
	if size := len(result.Failures); size > 0 {
		IDs := make([]string, 0, size)
		for _, failure := range result.Failures {
			IDs = append(IDs, strconv.Itoa(failure.ID))
		}
		w.Header().Set("X-Failed-Movie-IDs", strings.Join(IDs, ","))
		w.Header().Set("X-Failed-Movie-Count", strconv.Itoa(size))
	}
	json.NewEncoder(w).Encode(result.Movies)
}

func (h *Handler) search(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	movies, err := h.service.Search(r.Context(), q)
	if errors.Is(err, domain.ErrEmptyQuery) {
		http.Error(w, "Пустой запрос", http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, "Ошибка поиска", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(movies)
}

func (h *Handler) Router() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /search", h.search)
	mux.HandleFunc("GET /last-movie", h.getLastMovie)
	mux.HandleFunc("GET /load-movies", h.loadMovies)
	return mux
}
