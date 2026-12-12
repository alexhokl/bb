package command

import (
	"net/http"
	"strings"
	"testing"
)

func TestRunGetPipelineLog(t *testing.T) {
	tests := []struct {
		name    string
		step    string
		want    []string
		notWant []string
	}{
		{
			name: "all steps",
			want: []string{"==> Build SUCCESSFUL", "build output", "==> Deploy FAILED", "(no log available)"},
		},
		{
			name:    "one step, ignoring case",
			step:    "build",
			want:    []string{"==> Build", "build output"},
			notWant: []string{"Deploy"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &getPipelineLogOpts)
			getPipelineLogOpts = getPipelineLogOptions{buildNumber: 42, step: tt.step}
			api := keysUseRepo(t)
			api.handleJSON("GET "+keysPipelinesPath+"42", keysPipelineJSON(42, "{p1}", "COMPLETED", "FAILED"))
			api.handleJSON("GET "+keysPipelinesPath+"{p1}/steps/", keysStepsJSON)
			api.handle("GET "+keysPipelinesPath+"{p1}/steps/{s1}/log", func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte("build output"))
			})
			api.handleStatus("GET "+keysPipelinesPath+"{p1}/steps/{s2}/log", 404, `{"type":"error"}`)

			out, err := captureStdout(t, func() error { return runGetPipelineLog(nil, nil) })
			if err != nil {
				t.Fatalf("runGetPipelineLog() error = %v", err)
			}
			assertContains(t, out, tt.want...)
			for _, notWant := range tt.notWant {
				if strings.Contains(out, notWant) {
					t.Errorf("output contains %q:\n%s", notWant, out)
				}
			}
			if got := api.lastRequestTo("GET " + keysPipelinesPath + "{p1}/steps/{s1}/log").Auth; got != "Bearer test-token" {
				t.Errorf("Authorization = %q", got)
			}
		})
	}
}

func TestRunGetPipelineLogLatestOfCurrentBranch(t *testing.T) {
	restore(t, &getPipelineLogOpts)
	getPipelineLogOpts = getPipelineLogOptions{step: "Build"}
	api := keysUseRepo(t)
	api.handleJSON("GET "+keysPipelinesPath, `{"values":[`+keysPipelineJSON(42, "{p1}", "COMPLETED", "SUCCESSFUL")+`]}`)
	api.handleJSON("GET "+keysPipelinesPath+"{p1}/steps/", keysStepsJSON)
	api.handle("GET "+keysPipelinesPath+"{p1}/steps/{s1}/log", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("log of main"))
	})

	out, err := captureStdout(t, func() error { return runGetPipelineLog(nil, nil) })
	if err != nil {
		t.Fatalf("runGetPipelineLog() error = %v", err)
	}
	assertContains(t, out, "log of main")
}

func TestRunGetPipelineLogErrors(t *testing.T) {
	pipeline := func(api *fakeAPI) {
		api.handleJSON("GET "+keysPipelinesPath+"42", keysPipelineJSON(42, "{p1}", "COMPLETED", "FAILED"))
	}
	tests := []struct {
		name  string
		opts  getPipelineLogOptions
		setup func(*fakeAPI)
	}{
		{name: "invalid build number", opts: getPipelineLogOptions{buildNumber: -1}},
		{name: "pipeline not found", opts: getPipelineLogOptions{buildNumber: 42}, setup: func(api *fakeAPI) {
			api.handleStatus("GET "+keysPipelinesPath+"42", 404, `{"type":"error"}`)
		}},
		{name: "steps fail", opts: getPipelineLogOptions{buildNumber: 42}, setup: func(api *fakeAPI) {
			pipeline(api)
			api.handleError("GET " + keysPipelinesPath + "{p1}/steps/")
		}},
		{name: "unknown step", opts: getPipelineLogOptions{buildNumber: 42, step: "Test"}, setup: func(api *fakeAPI) {
			pipeline(api)
			api.handleJSON("GET "+keysPipelinesPath+"{p1}/steps/", keysStepsJSON)
		}},
		{name: "log fails", opts: getPipelineLogOptions{buildNumber: 42, step: "Build"}, setup: func(api *fakeAPI) {
			pipeline(api)
			api.handleJSON("GET "+keysPipelinesPath+"{p1}/steps/", keysStepsJSON)
			api.handleError("GET " + keysPipelinesPath + "{p1}/steps/{s1}/log")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &getPipelineLogOpts)
			getPipelineLogOpts = tt.opts
			api := keysUseRepo(t)
			if tt.setup != nil {
				tt.setup(api)
			}
			if _, err := captureStdout(t, func() error { return runGetPipelineLog(nil, nil) }); err == nil {
				t.Error("runGetPipelineLog() error = nil, want error")
			}
		})
	}
}
