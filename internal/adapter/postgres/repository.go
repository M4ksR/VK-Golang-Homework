package postgres

import (
	"M4ksR/VK-Golang-Homework.git/internal/domain"
	"context"
	"database/sql"
	"embed"
	"errors"
	"github.com/lib/pq"
)

//go:embed migrations/*.sql
var migrations embed.FS

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Migrate(ctx context.Context) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(815023)")
	if err != nil {
		return err
	}
	files, err := migrations.ReadDir("migrations")
	if err != nil {
		return err
	}
	for _, file := range files {
		query, err := migrations.ReadFile("migrations/" + file.Name())
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, string(query))
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *Repository) SaveMovie(ctx context.Context, m domain.Movie) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO movies (id, title, year, director) VALUES ($1, $2, $3, $4) ON CONFLICT (id) DO NOTHING`, m.ID, m.Title, m.Year, m.Director)
	return err
}

func (r *Repository) GetMovie(ctx context.Context, id int) (domain.Movie, error) {
	var m domain.Movie
	err := r.db.QueryRowContext(ctx, `SELECT id, title, year, director FROM movies WHERE id = $1`, id).Scan(&m.ID, &m.Title, &m.Year, &m.Director)
	if errors.Is(err, sql.ErrNoRows) {
		return m, domain.ErrMovieNotFound
	}
	return m, err
}

func (r *Repository) GetLastMovie(ctx context.Context) (domain.Movie, error) {
	var m domain.Movie
	err := r.db.QueryRowContext(ctx, `SELECT id, title, year, director FROM movies ORDER BY id DESC LIMIT 1`).Scan(&m.ID, &m.Title, &m.Year, &m.Director)
	if errors.Is(err, sql.ErrNoRows) {
		return m, domain.ErrNoMovies
	}
	return m, err
}

func (r *Repository) GetMovies(ctx context.Context, from, to int) ([]domain.Movie, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, title, year, director FROM movies WHERE id BETWEEN $1 AND $2 ORDER BY id`, from, to)
	if err != nil {
		return nil, err
	}
	return readMovies(rows)
}

func (r *Repository) AllMovies(ctx context.Context) ([]domain.Movie, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, title, year, director FROM movies ORDER BY id`)
	if err != nil {
		return nil, err
	}
	return readMovies(rows)
}

func (r *Repository) MoviesByIDs(ctx context.Context, ids []int) ([]domain.Movie, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, title, year, director FROM movies WHERE id = ANY($1) ORDER BY id`, pq.Array(ids))
	if err != nil {
		return nil, err
	}
	return readMovies(rows)
}

func readMovies(rows *sql.Rows) ([]domain.Movie, error) {
	defer rows.Close()
	movies := []domain.Movie{}
	for rows.Next() {
		var m domain.Movie
		err := rows.Scan(&m.ID, &m.Title, &m.Year, &m.Director)
		if err != nil {
			return nil, err
		}
		movies = append(movies, m)
	}
	return movies, rows.Err()
}
