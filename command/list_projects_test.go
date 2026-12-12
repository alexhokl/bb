package command

import (
	"testing"
)

func TestRunListProjects(t *testing.T) {
	restore(t, &listProjectsOpts)
	listProjectsOpts = listProjectsOptions{workspace: "ws"}
	api := useFakeAPI(t)
	api.handleJSON("GET "+repoProjectsPath, `{"values":[{"key":"PROJ","name":"Project"},{"key":"OPS","name":"Operations"}]}`)

	out, err := captureStdout(t, func() error { return runListProjects(nil, nil) })
	if err != nil {
		t.Fatalf("runListProjects() error = %v", err)
	}
	if out != "PROJ\tProject\nOPS\tOperations\n" {
		t.Errorf("output = %q", out)
	}
}

func TestRunListProjectsErrors(t *testing.T) {
	tests := []struct {
		name     string
		opts     listProjectsOptions
		apiError bool
	}{
		{name: "no workspace", opts: listProjectsOptions{}},
		{name: "API error", opts: listProjectsOptions{workspace: "ws"}, apiError: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &listProjectsOpts)
			listProjectsOpts = tt.opts
			api := useFakeAPI(t)
			if tt.apiError {
				api.handleError("GET " + repoProjectsPath)
			}
			repoRunExpectError(t, "runListProjects()", func() error { return runListProjects(nil, nil) })
		})
	}
}
