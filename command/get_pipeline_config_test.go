package command

import (
	"strings"
	"testing"
)

func TestRunGetPipelineConfig(t *testing.T) {
	tests := []struct {
		name   string
		opts   getPipelineConfigOptions
		path   string
		config string
		want   string
	}{
		{
			name:   "enabled, current repository",
			opts:   getPipelineConfigOptions{format: "text"},
			path:   keysPipelineConfigPath,
			config: `{"enabled":true}`,
			want:   "ws/repo: Pipelines enabled\n",
		},
		{
			name:   "disabled, given repository",
			opts:   getPipelineConfigOptions{workspace: "other", slug: "mono", format: "text"},
			path:   "/2.0/repositories/other/mono/pipelines_config",
			config: `{"enabled":false}`,
			want:   "other/mono: Pipelines disabled\n",
		},
		{
			name:   "JSON",
			opts:   getPipelineConfigOptions{format: "json"},
			path:   keysPipelineConfigPath,
			config: `{"enabled":true}`,
			want:   "{\n  \"workspace\": \"ws\",\n  \"slug\": \"repo\",\n  \"enabled\": true\n}\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &getPipelineConfigOpts)
			getPipelineConfigOpts = tt.opts
			api := keysUseRepo(t)
			api.handleJSON("GET "+tt.path, tt.config)

			out, err := captureStdout(t, func() error { return runGetPipelineConfig(nil, nil) })
			if err != nil {
				t.Fatalf("runGetPipelineConfig() error = %v", err)
			}
			if out != tt.want {
				t.Errorf("output = %q, want %q", out, tt.want)
			}
		})
	}
}

// A repository where Pipelines was never set up has no configuration, and
// Bitbucket answers 404 as it does for a repository that does not exist.
func TestRunGetPipelineConfigNeverSetUp(t *testing.T) {
	restore(t, &getPipelineConfigOpts)
	getPipelineConfigOpts = getPipelineConfigOptions{format: "text"}
	api := keysUseRepo(t)
	api.handleStatus("GET "+keysPipelineConfigPath, 404, `{"type":"error"}`)
	api.handleJSON("GET "+keysRepositoryPath, `{"slug":"repo","full_name":"ws/repo"}`)

	out, err := captureStdout(t, func() error { return runGetPipelineConfig(nil, nil) })
	if err != nil {
		t.Fatalf("runGetPipelineConfig() error = %v", err)
	}
	if out != "ws/repo: Pipelines disabled\n" {
		t.Errorf("output = %q", out)
	}
}

func TestRunGetPipelineConfigErrors(t *testing.T) {
	tests := []struct {
		name    string
		opts    getPipelineConfigOptions
		setup   func(*fakeAPI)
		wantMsg string
	}{
		{name: "invalid format", opts: getPipelineConfigOptions{format: "xml"}, wantMsg: "format"},
		{
			name: "repository not found",
			opts: getPipelineConfigOptions{format: "text"},
			setup: func(api *fakeAPI) {
				api.handleStatus("GET "+keysPipelineConfigPath, 404, `{"type":"error"}`)
				api.handleStatus("GET "+keysRepositoryPath, 404, `{"type":"error"}`)
			},
			wantMsg: "repository ws/repo not found",
		},
		{
			name: "repository check fails",
			opts: getPipelineConfigOptions{format: "text"},
			setup: func(api *fakeAPI) {
				api.handleStatus("GET "+keysPipelineConfigPath, 404, `{"type":"error"}`)
				api.handleError("GET " + keysRepositoryPath)
			},
			wantMsg: "failed to get repository ws/repo",
		},
		{
			name: "API error",
			opts: getPipelineConfigOptions{format: "text"},
			setup: func(api *fakeAPI) {
				api.handleError("GET " + keysPipelineConfigPath)
			},
			wantMsg: "failed to get Pipelines configuration",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &getPipelineConfigOpts)
			getPipelineConfigOpts = tt.opts
			api := keysUseRepo(t)
			if tt.setup != nil {
				tt.setup(api)
			}
			_, err := captureStdout(t, func() error { return runGetPipelineConfig(nil, nil) })
			if err == nil || !strings.Contains(err.Error(), tt.wantMsg) {
				t.Errorf("runGetPipelineConfig() error = %v, want it to contain %q", err, tt.wantMsg)
			}
		})
	}
}
