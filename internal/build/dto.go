package build

type BuildRequest struct {
	RepoURL string `json:"repo_url" binding:"required"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
