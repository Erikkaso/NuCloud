package services

import (
	"context"
	"errors"
	"fmt"
	"gitlab.com/gitlab-org/api/client-go/v3"
)

var (
	ErrInvalidRepoURL = errors.New("URL de repositório inválida")
	ErrPipeline       = errors.New("falha ao disparar pipeline")
)

type BuildService struct {
	gitlab_client_token   string
	gitlab_pipeline_token string
	project_id            string
}

func NewBuildService(client, pipeline, project_id string) *BuildService {
	return &BuildService{gitlab_client_token: client, gitlab_pipeline_token: pipeline, project_id: project_id}
}

func (s *BuildService) BuildApplication(ctx context.Context, repo_url string) error {
	git, err := gitlab.NewAuthSourceClient(gitlab.Unauthenticated{}, gitlab.WithDetailedNotFoundErrors())
	if err != nil {
		return err
	}

	projectID := s.project_id
	opts := &gitlab.RunPipelineTriggerOptions{
		Ref:   new("main"),
		Token: new(s.gitlab_pipeline_token),
		Variables: map[string]string{
			"REPO_URL": repo_url,
		},
	}

	_, _, err = git.PipelineTriggers.RunPipelineTrigger(projectID, opts, gitlab.WithContext(ctx))
	if err != nil {
		return fmt.Errorf("%w: %w", ErrPipeline, err)
	}
	return nil
}
