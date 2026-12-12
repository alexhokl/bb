package command

import (
	"net/http"
	"testing"
)

const repoProjectsPath = "/2.0/workspaces/ws/projects"

func TestCreateProjectOptions_Validate(t *testing.T) {
	tests := []struct {
		name    string
		opts    createProjectOptions
		wantErr bool
	}{
		{name: "valid", opts: createProjectOptions{workspace: "ws", name: "Project", key: "PROJ"}},
		{name: "no workspace", opts: createProjectOptions{name: "Project", key: "PROJ"}, wantErr: true},
		{name: "no name", opts: createProjectOptions{workspace: "ws", key: "PROJ"}, wantErr: true},
		{name: "no key", opts: createProjectOptions{workspace: "ws", name: "Project"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.opts.validate(); (err != nil) != tt.wantErr {
				t.Errorf("validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestRunCreateProject(t *testing.T) {
	tests := []struct {
		name   string
		opts   createProjectOptions
		status int
	}{
		{name: "created", opts: createProjectOptions{workspace: "ws", name: "Project", key: "PROJ", description: "Desc", isPrivate: true}, status: http.StatusCreated},
		{name: "public, OK status", opts: createProjectOptions{workspace: "ws", name: "Project", key: "PROJ"}, status: http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &createProjectOpts)
			createProjectOpts = tt.opts
			api := useFakeAPI(t)
			api.handleStatus("POST "+repoProjectsPath, tt.status, `{"name":"Project","key":"PROJ"}`)

			out, err := captureStdout(t, func() error { return runCreateProject(nil, nil) })
			if err != nil {
				t.Fatalf("runCreateProject() error = %v", err)
			}
			assertContains(t, out, "Project created successfully: Project (PROJ)")

			req := api.lastRequestTo("POST " + repoProjectsPath)
			if req.Auth != "Bearer test-token" {
				t.Errorf("Authorization = %q, want the saved token", req.Auth)
			}
			body := repoDecodeBody(t, req)
			if body["name"] != "Project" || body["key"] != "PROJ" || body["is_private"] != tt.opts.isPrivate {
				t.Errorf("body = %v", body)
			}
			if _, ok := body["type"]; ok {
				t.Errorf("body must not carry a type, which Bitbucket rejects: %v", body)
			}
			_, hasDescription := body["description"]
			if hasDescription != (tt.opts.description != "") {
				t.Errorf("description present = %v, want %v", hasDescription, tt.opts.description != "")
			}
		})
	}
}

func TestRunCreateProjectErrors(t *testing.T) {
	valid := createProjectOptions{workspace: "ws", name: "Project", key: "PROJ"}
	tests := []struct {
		name   string
		opts   createProjectOptions
		status int
		body   string
	}{
		{name: "invalid options", opts: createProjectOptions{workspace: "ws"}},
		{name: "API error", opts: valid, status: http.StatusBadRequest, body: `{"error":{"message":"key taken"}}`},
		{name: "invalid response", opts: valid, status: http.StatusCreated, body: `oops`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &createProjectOpts)
			createProjectOpts = tt.opts
			api := useFakeAPI(t)
			if tt.status != 0 {
				api.handleStatus("POST "+repoProjectsPath, tt.status, tt.body)
			}
			repoRunExpectError(t, "runCreateProject()", func() error { return runCreateProject(nil, nil) })
		})
	}
}
