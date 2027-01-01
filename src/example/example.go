package example

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

type pipelineTrigger func(
	clientToken string,
	projectID string,
	pipelineToken string,
	repoURL string,
) error

func buildAppHandler(trigger pipelineTrigger) gin.HandlerFunc {
	return func(c *gin.Context) {
		err := trigger(
			os.Getenv("GITLAB_CLIENT_TOKEN"),
			os.Getenv("PROJECT_ID"),
			os.Getenv("GITLAB_PIPELINE_TOKEN"),
			c.PostForm("url"),
		)

		if err != nil {
			log.Printf("Failed to trigger pipeline: %v", err)
			c.JSON(500, gin.H{"warning": "INTERNAL ERROR"})
			return
		}

		c.JSON(200, gin.H{"warning": "operação bem sucedida"})
	}
}
