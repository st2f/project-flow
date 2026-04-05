package project

import "time"

type Project struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	RepoURL     string    `json:"repo_url"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

type CreateInput struct {
	Name        string `json:"name"`
	RepoURL     string `json:"repo_url"`
	Description string `json:"description"`
}
