package example

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestBuildAppHandlerSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Setenv("GITLAB_CLIENT_TOKEN", "client-token")
	t.Setenv("PROJECT_ID", "12345")
	t.Setenv("GITLAB_PIPELINE_TOKEN", "pipeline-token")

	var called bool

	fakeTrigger := func(clientToken, projectID, pipelineToken, repoURL string) error {
		called = true

		if clientToken != "client-token" {
			t.Errorf("unexpected client token: %s", clientToken)
		}
		if projectID != "12345" {
			t.Errorf("unexpected project ID: %s", projectID)
		}
		if pipelineToken != "pipeline-token" {
			t.Errorf("unexpected pipeline token: %s", pipelineToken)
		}
		if repoURL != "https://example.com/repo.git" {
			t.Errorf("unexpected repository URL: %s", repoURL)
		}

		return nil
	}

	router := gin.New()
	router.POST("/buildapp", buildAppHandler(fakeTrigger))

	form := url.Values{}
	form.Set("url", "https://example.com/repo.git")

	req := httptest.NewRequest(
		http.MethodPost,
		"/buildapp",
		strings.NewReader(form.Encode()),
	)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}

	if !called {
		t.Error("expected pipeline trigger to be called")
	}

	if !strings.Contains(recorder.Body.String(), "operação bem sucedida") {
		t.Errorf("unexpected response body: %s", recorder.Body.String())
	}
}

func TestBuildAppHandlerError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	fakeTrigger := func(_, _, _, _ string) error {
		return errors.New("GitLab API error")
	}

	router := gin.New()
	router.POST("/buildapp", buildAppHandler(fakeTrigger))

	form := url.Values{}
	form.Set("url", "https://example.com/repo.git")

	req := httptest.NewRequest(
		http.MethodPost,
		"/buildapp",
		strings.NewReader(form.Encode()),
	)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf(
			"expected status %d, got %d",
			http.StatusInternalServerError,
			recorder.Code,
		)
	}

	if !strings.Contains(recorder.Body.String(), "INTERNAL ERROR") {
		t.Errorf("unexpected response body: %s", recorder.Body.String())
	}
}
