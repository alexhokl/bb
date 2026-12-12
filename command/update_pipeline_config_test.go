package command

import (
	"io"
	"net/http"
	"testing"
)

func TestUpdatePipelineConfigOptions_Validate(t *testing.T) {
	tests := []struct {
		name    string
		opts    updatePipelineConfigOptions
		wantErr bool
	}{
		{name: "enable", opts: updatePipelineConfigOptions{enable: true, format: pipelineFormatText}},
		{name: "disable", opts: updatePipelineConfigOptions{disable: true, format: pipelineFormatJSON}},
		{name: "neither", opts: updatePipelineConfigOptions{format: pipelineFormatText}, wantErr: true},
		{name: "both", opts: updatePipelineConfigOptions{enable: true, disable: true, format: pipelineFormatText}, wantErr: true},
		{name: "invalid format", opts: updatePipelineConfigOptions{enable: true, format: "xml"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.opts.validate(); (err != nil) != tt.wantErr {
				t.Errorf("validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestRunUpdatePipelineConfig(t *testing.T) {
	tests := []struct {
		name     string
		opts     updatePipelineConfigOptions
		wantBody string
		want     string
	}{
		{name: "enable", opts: updatePipelineConfigOptions{enable: true, format: pipelineFormatText}, wantBody: `{"enabled":true}`, want: "ws/repo: Pipelines enabled\n"},
		{name: "disable", opts: updatePipelineConfigOptions{disable: true, format: pipelineFormatText}, wantBody: `{"enabled":false}`, want: "ws/repo: Pipelines disabled\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &updatePipelineConfigOpts)
			updatePipelineConfigOpts = tt.opts
			api := keysUseRepo(t)
			api.handle("PUT "+keysPipelineConfigPath, func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				keysWriteJSON(w, string(body))
			})

			out, err := captureStdout(t, func() error { return runUpdatePipelineConfig(nil, nil) })
			if err != nil {
				t.Fatalf("runUpdatePipelineConfig() error = %v", err)
			}
			if got := api.lastRequestTo("PUT " + keysPipelineConfigPath).Body; got != tt.wantBody {
				t.Errorf("body = %s, want %s", got, tt.wantBody)
			}
			if out != tt.want {
				t.Errorf("output = %q, want %q", out, tt.want)
			}
		})
	}
}

func TestRunUpdatePipelineConfigErrors(t *testing.T) {
	tests := []struct {
		name     string
		opts     updatePipelineConfigOptions
		apiError bool
	}{
		{name: "neither enable nor disable", opts: updatePipelineConfigOptions{format: pipelineFormatText}},
		{name: "API error", opts: updatePipelineConfigOptions{enable: true, format: pipelineFormatText}, apiError: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &updatePipelineConfigOpts)
			updatePipelineConfigOpts = tt.opts
			api := keysUseRepo(t)
			if tt.apiError {
				api.handleError("PUT " + keysPipelineConfigPath)
			}
			if _, err := captureStdout(t, func() error { return runUpdatePipelineConfig(nil, nil) }); err == nil {
				t.Error("runUpdatePipelineConfig() error = nil, want error")
			}
		})
	}
}
