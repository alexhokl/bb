package command

import (
	"testing"
)

func TestCreateRepositoryOptions_Validate(t *testing.T) {
	tests := []struct {
		name    string
		opts    createRepositoryOptions
		wantErr bool
	}{
		{name: "git", opts: createRepositoryOptions{workspace: "ws", name: "repo", scm: "git"}},
		{name: "hg", opts: createRepositoryOptions{workspace: "ws", name: "repo", scm: "hg"}},
		{name: "no workspace", opts: createRepositoryOptions{name: "repo", scm: "git"}, wantErr: true},
		{name: "no name", opts: createRepositoryOptions{workspace: "ws", scm: "git"}, wantErr: true},
		{name: "invalid scm", opts: createRepositoryOptions{workspace: "ws", name: "repo", scm: "svn"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.opts.validate(); (err != nil) != tt.wantErr {
				t.Errorf("validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestRunCreateRepository(t *testing.T) {
	restore(t, &createRepositoryOpts)
	createRepositoryOpts = createRepositoryOptions{workspace: "ws", name: "repo", description: "A repo", isPrivate: true, scm: "git"}
	api := useFakeAPI(t)
	api.handleJSON("POST /2.0/repositories/ws/repo", `{"full_name":"ws/repo"}`)

	out, err := captureStdout(t, func() error { return runCreateRepository(nil, nil) })
	if err != nil {
		t.Fatalf("runCreateRepository() error = %v", err)
	}
	assertContains(t, out, "Repository created successfully: ws/repo")

	req := api.lastRequestTo("POST /2.0/repositories/ws/repo")
	if req.Auth != "Bearer test-token" {
		t.Errorf("Authorization = %q, want the saved token", req.Auth)
	}
	body := decodeJSONBody(t, req)
	if body["type"] != "repository" || body["name"] != "repo" || body["description"] != "A repo" || body["is_private"] != true || body["scm"] != "git" {
		t.Errorf("body = %v", body)
	}
}

func TestRunCreateRepositoryErrors(t *testing.T) {
	tests := []struct {
		name     string
		opts     createRepositoryOptions
		apiError bool
	}{
		{name: "invalid options", opts: createRepositoryOptions{workspace: "ws", name: "repo"}},
		{name: "API error", opts: createRepositoryOptions{workspace: "ws", name: "repo", scm: "git"}, apiError: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &createRepositoryOpts)
			createRepositoryOpts = tt.opts
			api := useFakeAPI(t)
			if tt.apiError {
				api.handleError("POST /2.0/repositories/ws/repo")
			}
			repoRunExpectError(t, "runCreateRepository()", func() error { return runCreateRepository(nil, nil) })
		})
	}
}
