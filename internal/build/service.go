package build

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

type Service struct {
	pipelineToken string
	projectID     string
}

func NewService(pipelineToken, projectID string) *Service {
	return &Service{
		pipelineToken: pipelineToken,
		projectID:     projectID,
	}
}

func (s *Service) BuildApplication(
	ctx context.Context,
	repoURL string,
) error {
	git, err := gitlab.NewAuthSourceClient(
		gitlab.Unauthenticated{},
		gitlab.WithDetailedNotFoundErrors(),
	)
	if err != nil {
		return err
	}

	opts := &gitlab.RunPipelineTriggerOptions{
		Ref:   new("main"),
		Token: new(s.pipelineToken),
		Variables: map[string]string{
			"REPO_URL": repoURL,
		},
	}

	_, _, err = git.PipelineTriggers.RunPipelineTrigger(
		s.projectID,
		opts,
		gitlab.WithContext(ctx),
	)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrPipeline, err)
	}

	return nil
}
