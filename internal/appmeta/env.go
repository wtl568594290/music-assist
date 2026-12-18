package appmeta

import (
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

const (
	EnvGiteeAccessToken  = "GITEE_ACCESS_TOKEN"
	EnvGithubAccessToken = "GITHUB_ACCESS_TOKEN"
)

func LoadEnv() {
	candidates := []string{".env"}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), ".env"))
	}
	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			_ = godotenv.Load(path)
			return
		}
	}
}

func GiteeAccessToken() string {
	return os.Getenv(EnvGiteeAccessToken)
}

func GithubAccessToken() string {
	return os.Getenv(EnvGithubAccessToken)
}
