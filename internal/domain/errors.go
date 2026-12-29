package domain

import "errors"

var ErrMovieNotFound = errors.New("Фильм не найден")
var ErrNoMovies = errors.New("Фильмов нет")
var ErrEmptyQuery = errors.New("Пустой запрос")
var ErrInvalidRange = errors.New("Неверный диапазон")
