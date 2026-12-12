package command

import (
	"strings"
	"testing"
)

func TestRunUpdateRepository(t *testing.T) {
	tests := []struct {
		name     string
		opts     updateRepositoryOptions
		response string
		want     []string
		notWant  []string
	}{
		{
			name:     "project and main branch",
			opts:     updateRepositoryOptions{workspace: "ws", slug: "repo", projectKey: "PROJ", mainBranch: "develop"},
			response: `{"full_name":"ws/repo","project":{"name":"Project","key":"PROJ"},"mainbranch":{"name":"develop"}}`,
			want:     []string{"Repository updated successfully: ws/repo", "Project: Project (PROJ)", "Main branch: develop"},
		},
		{
			name:     "response without project or main branch",
			opts:     updateRepositoryOptions{workspace: "ws", slug: "repo", projectKey: "PROJ"},
			response: `{"full_name":"ws/repo"}`,
			want:     []string{"Repository updated successfully: ws/repo"},
			notWant:  []string{"Project:", "Main branch:"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &updateRepositoryOpts)
			updateRepositoryOpts = tt.opts
			api := useFakeAPI(t)
			api.handleJSON("PUT /2.0/repositories/ws/repo", tt.response)

			out, err := captureStdout(t, func() error { return runUpdateRepository(nil, nil) })
			if err != nil {
				t.Fatalf("runUpdateRepository() error = %v", err)
			}
			assertContains(t, out, tt.want...)
			for _, s := range tt.notWant {
				if strings.Contains(out, s) {
					t.Errorf("output contains %q:\n%s", s, out)
				}
			}

			body := decodeJSONBody(t, api.lastRequestTo("PUT /2.0/repositories/ws/repo"))
			project, _ := body["project"].(map[string]any)
			if project == nil || project["key"] != "PROJ" {
				t.Errorf("body project = %v, want key PROJ", body["project"])
			}
			_, hasMainBranch := body["mainbranch"]
			if hasMainBranch != (tt.opts.mainBranch != "") {
				t.Errorf("body mainbranch present = %v, want %v", hasMainBranch, tt.opts.mainBranch != "")
			}
		})
	}
}

func TestRunUpdateRepositoryErrors(t *testing.T) {
	tests := []struct {
		name     string
		opts     updateRepositoryOptions
		apiError bool
	}{
		{name: "nothing to update", opts: updateRepositoryOptions{workspace: "ws", slug: "repo"}},
		{name: "API error", opts: updateRepositoryOptions{workspace: "ws", slug: "repo", mainBranch: "main"}, apiError: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &updateRepositoryOpts)
			updateRepositoryOpts = tt.opts
			api := useFakeAPI(t)
			if tt.apiError {
				api.handleError("PUT /2.0/repositories/ws/repo")
			}
			repoRunExpectError(t, "runUpdateRepository()", func() error { return runUpdateRepository(nil, nil) })
		})
	}
}

func TestUpdateRepositoryOptions_Validate(t *testing.T) {
	tests := []struct {
		name    string
		opts    updateRepositoryOptions
		wantErr bool
	}{
		{
			name:    "project key only",
			opts:    updateRepositoryOptions{workspace: "w", slug: "s", projectKey: "P"},
			wantErr: false,
		},
		{
			name:    "main branch only",
			opts:    updateRepositoryOptions{workspace: "w", slug: "s", mainBranch: "main"},
			wantErr: false,
		},
		{
			name:    "project key and main branch",
			opts:    updateRepositoryOptions{workspace: "w", slug: "s", projectKey: "P", mainBranch: "main"},
			wantErr: false,
		},
		{
			name:    "nothing to update",
			opts:    updateRepositoryOptions{workspace: "w", slug: "s"},
			wantErr: true,
		},
		{
			name:    "missing workspace",
			opts:    updateRepositoryOptions{slug: "s", mainBranch: "main"},
			wantErr: true,
		},
		{
			name:    "missing slug",
			opts:    updateRepositoryOptions{workspace: "w", mainBranch: "main"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.opts.validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("updateRepositoryOptions.validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestBuildRepositoryUpdate(t *testing.T) {
	t.Run("main branch only", func(t *testing.T) {
		repo := buildRepositoryUpdate(updateRepositoryOptions{mainBranch: "production"})
		if repo.Project != nil {
			t.Errorf("Project = %v, want nil", repo.Project)
		}
		if repo.Mainbranch == nil || repo.Mainbranch.Name != "production" {
			t.Errorf("Mainbranch = %v, want production", repo.Mainbranch)
		}
	})

	t.Run("project key only", func(t *testing.T) {
		repo := buildRepositoryUpdate(updateRepositoryOptions{projectKey: "P"})
		if repo.Mainbranch != nil {
			t.Errorf("Mainbranch = %v, want nil", repo.Mainbranch)
		}
		if repo.Project == nil || repo.Project.Key != "P" {
			t.Errorf("Project = %v, want key P", repo.Project)
		}
	})
}
