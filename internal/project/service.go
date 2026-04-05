package project

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"project-flow/internal/events"
)

var (
	ErrInvalidProject      = errors.New("invalid project input")
	ErrNameRequired        = errors.New("name is required")
	ErrRepoURLRequired     = errors.New("repo_url is required")
	ErrDescriptionRequired = errors.New("description is required")
)

type Service struct {
	repository *Repository
	publisher  events.Publisher
}

func NewService(repository *Repository, publisher events.Publisher) *Service {
	return &Service{
		repository: repository,
		publisher:  publisher,
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (Project, error) {
	sanitized, err := validateAndSanitizeCreateInput(input)
	if err != nil {
		return Project{}, err
	}

	project, err := s.repository.Create(ctx, sanitized)
	if err != nil {
		return Project{}, err
	}

	event := events.ProjectAdded{
		ID:        project.ID,
		Name:      project.Name,
		RepoURL:   project.RepoURL,
		CreatedAt: project.CreatedAt,
	}

	if err := s.publisher.PublishProjectAdded(ctx, event); err != nil {
		return Project{}, err
	}

	return project, nil
}

func validateAndSanitizeCreateInput(input CreateInput) (CreateInput, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.RepoURL = strings.TrimSpace(input.RepoURL)
	input.Description = strings.TrimSpace(input.Description)

	if input.Name == "" {
		return CreateInput{}, fmt.Errorf("%w: %w", ErrInvalidProject, ErrNameRequired)
	}

	if input.RepoURL == "" {
		return CreateInput{}, fmt.Errorf("%w: %w", ErrInvalidProject, ErrRepoURLRequired)
	}

	if input.Description == "" {
		return CreateInput{}, fmt.Errorf("%w: %w", ErrInvalidProject, ErrDescriptionRequired)
	}

	return input, nil
}
