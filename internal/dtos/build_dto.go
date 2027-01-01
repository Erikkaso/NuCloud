package dtos

type BuildRequest struct {
	RepoUrl string `json:"repo_url" binding:"required"`
}
