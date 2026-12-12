package command

import (
	"encoding/json"
	"path/filepath"
	"testing"
)

func TestRunCreateEnvironmentVariables(t *testing.T) {
	tests := []struct {
		name      string
		opts      func(t *testing.T) createEnvironmentVariableOptions
		wantValue string
	}{
		{
			name: "value from flag, secret",
			opts: func(t *testing.T) createEnvironmentVariableOptions {
				return createEnvironmentVariableOptions{name: "Production", key: "TOKEN", value: "s3cret", isSecret: true}
			},
			wantValue: "s3cret",
		},
		{
			name: "value from file",
			opts: func(t *testing.T) createEnvironmentVariableOptions {
				return createEnvironmentVariableOptions{name: "Production", key: "CERT", valueFilePath: keysWriteFile(t, "cert.pem", "-----BEGIN-----")}
			},
			wantValue: "-----BEGIN-----",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &createEnvironmentVariableOpts)
			opts := tt.opts(t)
			createEnvironmentVariableOpts = opts
			api := keysUseRepo(t)
			api.handleJSON("GET "+keysEnvironmentsPath+"/", keysEnvironmentsJSON)
			api.handleStatus("POST "+keysVariablesPath("{e2}"), 201, `{"uuid":"{v9}"}`)

			out, err := captureStdout(t, func() error { return runCreateEnvironmentVariables(nil, nil) })
			if err != nil {
				t.Fatalf("runCreateEnvironmentVariables() error = %v", err)
			}
			if out != "Environment variable created successfully\n" {
				t.Errorf("output = %q", out)
			}

			var body struct {
				Key     string `json:"key"`
				Value   string `json:"value"`
				Secured bool   `json:"secured"`
			}
			req := api.lastRequestTo("POST " + keysVariablesPath("{e2}"))
			if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
				t.Fatalf("decode body %q: %v", req.Body, err)
			}
			if body.Key != opts.key || body.Value != tt.wantValue || body.Secured != opts.isSecret {
				t.Errorf("body = %s", req.Body)
			}
		})
	}
}

func TestRunCreateEnvironmentVariablesErrors(t *testing.T) {
	environments := func(api *fakeAPI) {
		api.handleJSON("GET "+keysEnvironmentsPath+"/", keysEnvironmentsJSON)
	}
	tests := []struct {
		name  string
		opts  createEnvironmentVariableOptions
		setup func(*fakeAPI)
	}{
		{name: "neither value nor file", opts: createEnvironmentVariableOptions{name: "Production", key: "K"}, setup: environments},
		{name: "both value and file", opts: createEnvironmentVariableOptions{name: "Production", key: "K", value: "v", valueFilePath: "value.txt"}, setup: environments},
		{name: "file does not exist", opts: createEnvironmentVariableOptions{name: "Production", key: "K", valueFilePath: filepath.Join("missing", "value.txt")}, setup: environments},
		{name: "unknown environment", opts: createEnvironmentVariableOptions{name: "QA", key: "K", value: "v"}, setup: environments},
		{name: "API error", opts: createEnvironmentVariableOptions{name: "Production", key: "K", value: "v"}, setup: func(api *fakeAPI) {
			environments(api)
			api.handleError("POST " + keysVariablesPath("{e2}"))
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &createEnvironmentVariableOpts)
			createEnvironmentVariableOpts = tt.opts
			api := keysUseRepo(t)
			tt.setup(api)
			if _, err := captureStdout(t, func() error { return runCreateEnvironmentVariables(nil, nil) }); err == nil {
				t.Error("runCreateEnvironmentVariables() error = nil, want error")
			}
			if n := len(api.requestsTo("POST " + keysVariablesPath("{e2}"))); n != 0 && tt.name != "API error" {
				t.Errorf("sent %d create requests, want none", n)
			}
		})
	}
}
