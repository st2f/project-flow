package project

import (
	"context"
	"database/sql"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, input CreateInput) (Project, error) {
	const query = `
INSERT INTO projects (name, repo_url, description)
VALUES ($1, $2, $3)
RETURNING id, name, repo_url, description, created_at;`

	var project Project

	err := r.db.QueryRowContext(
		ctx,
		query,
		input.Name,
		input.RepoURL,
		input.Description,
	).Scan(
		&project.ID,
		&project.Name,
		&project.RepoURL,
		&project.Description,
		&project.CreatedAt,
	)
	if err != nil {
		return Project{}, err
	}

	return project, nil
}
