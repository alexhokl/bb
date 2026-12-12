package command

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
)

// Paths of the fake API used by the pipeline, environment and key command
// tests, for the repository ws/repo.
const (
	keysPipelinesPath      = "/2.0/repositories/ws/repo/pipelines/"
	keysPipelineConfigPath = "/2.0/repositories/ws/repo/pipelines_config"
	keysRepositoryPath     = "/2.0/repositories/ws/repo"
	keysEnvironmentsPath   = "/2.0/repositories/ws/repo/environments"
	keysUserPath           = "/2.0/user"
	keysUserUUID           = "{u1}"
)

// keysPipelineJSON returns a pipeline with the given build number, UUID,
// state name and result (empty for none).
func keysPipelineJSON(buildNumber int, uuid, state, result string) string {
	resultJSON := ""
	if result != "" {
		resultJSON = fmt.Sprintf(`,"result":{"name":%q}`, result)
	}
	return fmt.Sprintf(`{"uuid":%q,"build_number":%d,
		"state":{"name":%q%s},
		"target":{"ref_type":"branch","ref_name":"main","commit":{"hash":"0123456789abcdef"}},
		"trigger":{"name":"PUSH"},
		"creator":{"display_name":"Alex"},
		"created_on":"2026-01-01T00:00:00Z","completed_on":"2026-01-01T00:01:05Z",
		"duration_in_seconds":65}`, uuid, buildNumber, state, resultJSON)
}

// keysEnvironmentsJSON is a page of the environments of ws/repo.
const keysEnvironmentsJSON = `{"values":[
	{"uuid":"{e1}","name":"Staging","environment_type":{"name":"Staging"}},
	{"uuid":"{e2}","name":"Production","environment_type":{"name":"Production"}}
]}`

// keysVariablesPath returns the path of the deployment variables of an
// environment of ws/repo.
func keysVariablesPath(envUUID string) string {
	return "/2.0/repositories/ws/repo/deployments_config/environments/" + envUUID + "/variables"
}

// keysStepsJSON is a page of two steps of pipeline {p1}.
const keysStepsJSON = `{"values":[
	{"uuid":"{s1}","name":"Build","state":{"name":"COMPLETED","result":{"name":"SUCCESSFUL"}},"duration_in_seconds":30},
	{"uuid":"{s2}","name":"Deploy","state":{"name":"COMPLETED","result":{"name":"FAILED"}},"duration_in_seconds":5}
]}`

// keysUseRepo creates a git repository on branch main with origin
// ws/repo on Bitbucket, and a fake API, for the duration of the test.
func keysUseRepo(t *testing.T) *fakeAPI {
	t.Helper()
	newGitRepo(t, "git@bitbucket.org:ws/repo.git")
	return useFakeAPI(t)
}

// keysPipeStdin replaces os.Stdin with a pipe holding content for the
// duration of the test.
func keysPipeStdin(t *testing.T, content string) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe() error = %v", err)
	}
	original := os.Stdin
	os.Stdin = r
	t.Cleanup(func() {
		os.Stdin = original
		_ = r.Close()
	})
	if _, err := w.WriteString(content); err != nil {
		t.Fatalf("write stdin: %v", err)
	}
	_ = w.Close()
}

// keysUserJSON is the current user of the fake API.
const keysUserJSON = `{"uuid":"` + keysUserUUID + `","display_name":"Alex"}`

// keysWriteJSON writes body as a JSON response.
func keysWriteJSON(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = fmt.Fprint(w, body)
}

// keysLines returns the non-empty lines of s.
func keysLines(s string) []string {
	var lines []string
	for _, line := range strings.Split(s, "\n") {
		if strings.TrimSpace(line) != "" {
			lines = append(lines, line)
		}
	}
	return lines
}
