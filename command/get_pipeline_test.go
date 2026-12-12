package command

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestRunGetPipelineLatestOfCurrentBranch(t *testing.T) {
	restore(t, &getPipelineOpts)
	getPipelineOpts = getPipelineOptions{format: "text", interval: 10}
	api := keysUseRepo(t)
	api.handleJSON("GET "+keysPipelinesPath, `{"values":[`+keysPipelineJSON(42, "{p1}", "COMPLETED", "SUCCESSFUL")+`]}`)
	api.handleJSON("GET "+keysPipelinesPath+"{p1}/steps/", keysStepsJSON)

	out, err := captureStdout(t, func() error { return runGetPipeline(nil, nil) })
	if err != nil {
		t.Fatalf("runGetPipeline() error = %v", err)
	}
	assertContains(t, out,
		"Pipeline #42", "SUCCESSFUL",
		"Target:    main", "Commit:    0123456", "Trigger:   PUSH", "Creator:   Alex",
		"Created:", "Completed:", "Duration:  1m5s",
		"URL:       https://bitbucket.org/ws/repo/pipelines/results/42",
		"Steps:", "Build 30s", "Deploy 5s", "FAILED",
	)

	query, err := url.ParseQuery(api.lastRequestTo("GET " + keysPipelinesPath).Query)
	if err != nil {
		t.Fatal(err)
	}
	if query.Get("target.branch") != "main" || query.Get("pagelen") != "1" || query.Get("sort") != "-created_on" {
		t.Errorf("query = %v, want the latest pipeline of branch main", query)
	}
}

func TestRunGetPipelineByBuildNumberJSON(t *testing.T) {
	restore(t, &getPipelineOpts)
	getPipelineOpts = getPipelineOptions{buildNumber: 42, format: "json", interval: 10}
	api := keysUseRepo(t)
	api.handleJSON("GET "+keysPipelinesPath+"42", keysPipelineJSON(42, "{p1}", "COMPLETED", "SUCCESSFUL"))
	api.handleJSON("GET "+keysPipelinesPath+"{p1}/steps/", keysStepsJSON)

	out, err := captureStdout(t, func() error { return runGetPipeline(nil, nil) })
	if err != nil {
		t.Fatalf("runGetPipeline() error = %v", err)
	}
	var got struct {
		BuildNumber int `json:"build_number"`
		Steps       []struct {
			Name string `json:"name"`
		} `json:"steps"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, out)
	}
	if got.BuildNumber != 42 || len(got.Steps) != 2 || got.Steps[0].Name != "Build" {
		t.Errorf("output = %s", out)
	}
}

func TestRunGetPipelineStepsPagination(t *testing.T) {
	restore(t, &getPipelineOpts)
	getPipelineOpts = getPipelineOptions{buildNumber: 42, format: "text", interval: 10}
	api := keysUseRepo(t)
	api.handleJSON("GET "+keysPipelinesPath+"42", keysPipelineJSON(42, "{p1}", "COMPLETED", "SUCCESSFUL"))
	api.handleJSON("GET "+keysPipelinesPath+"{p1}/steps/",
		`{"values":[{"uuid":"{s1}","name":"First"}],"next":"`+api.URL("/2.0/repositories/ws/repo/pipelines/p1/steps-page-2")+`"}`)
	api.handleJSON("GET /2.0/repositories/ws/repo/pipelines/p1/steps-page-2", `{"values":[{"uuid":"{s2}","name":"Second"}]}`)

	out, err := captureStdout(t, func() error { return runGetPipeline(nil, nil) })
	if err != nil {
		t.Fatalf("runGetPipeline() error = %v", err)
	}
	assertContains(t, out, "First", "Second")
}

func TestRunGetPipelineWait(t *testing.T) {
	tests := []struct {
		name    string
		result  string
		wantErr bool
	}{
		{name: "successful", result: "SUCCESSFUL"},
		{name: "failed", result: "FAILED", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &getPipelineOpts)
			getPipelineOpts = getPipelineOptions{buildNumber: 42, format: "text", wait: true, interval: 1}
			api := keysUseRepo(t)
			polls := 0
			api.handle("GET "+keysPipelinesPath+"42", func(w http.ResponseWriter, r *http.Request) {
				keysWriteJSON(w, keysPipelineJSON(42, "{p1}", "IN_PROGRESS", ""))
			})
			api.handle("GET "+keysPipelinesPath+"{p1}", func(w http.ResponseWriter, r *http.Request) {
				polls++
				keysWriteJSON(w, keysPipelineJSON(42, "{p1}", "COMPLETED", tt.result))
			})
			api.handleJSON("GET "+keysPipelinesPath+"{p1}/steps/", `{"values":[]}`)

			out, err := captureStdout(t, func() error { return runGetPipeline(nil, nil) })
			if (err != nil) != tt.wantErr {
				t.Fatalf("runGetPipeline() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && !strings.Contains(err.Error(), tt.result) {
				t.Errorf("error = %v, want it to name the result %s", err, tt.result)
			}
			if polls != 1 {
				t.Errorf("polls = %d, want 1", polls)
			}
			assertContains(t, out, "Pipeline #42 is IN_PROGRESS; waiting...", tt.result)
		})
	}
}

func TestRunGetPipelineErrors(t *testing.T) {
	tests := []struct {
		name  string
		opts  getPipelineOptions
		setup func(*fakeAPI)
	}{
		{name: "invalid build number", opts: getPipelineOptions{buildNumber: -1, format: "text"}},
		{name: "pipeline not found", opts: getPipelineOptions{buildNumber: 42, format: "text"}, setup: func(api *fakeAPI) {
			api.handleStatus("GET "+keysPipelinesPath+"42", 404, `{"type":"error"}`)
		}},
		{name: "no pipelines on branch", opts: getPipelineOptions{format: "text"}, setup: func(api *fakeAPI) {
			api.handleJSON("GET "+keysPipelinesPath, `{"values":[]}`)
		}},
		{name: "listing fails", opts: getPipelineOptions{format: "text"}, setup: func(api *fakeAPI) {
			api.handleError("GET " + keysPipelinesPath)
		}},
		{name: "steps fail", opts: getPipelineOptions{buildNumber: 42, format: "text"}, setup: func(api *fakeAPI) {
			api.handleJSON("GET "+keysPipelinesPath+"42", keysPipelineJSON(42, "{p1}", "COMPLETED", "SUCCESSFUL"))
			api.handleError("GET " + keysPipelinesPath + "{p1}/steps/")
		}},
		{name: "polling fails", opts: getPipelineOptions{buildNumber: 42, format: "json", wait: true, interval: 1}, setup: func(api *fakeAPI) {
			api.handleJSON("GET "+keysPipelinesPath+"42", keysPipelineJSON(42, "{p1}", "PENDING", ""))
			api.handleError("GET " + keysPipelinesPath + "{p1}")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &getPipelineOpts)
			getPipelineOpts = tt.opts
			api := keysUseRepo(t)
			if tt.setup != nil {
				tt.setup(api)
			}
			if _, err := captureStdout(t, func() error { return runGetPipeline(nil, nil) }); err == nil {
				t.Error("runGetPipeline() error = nil, want error")
			}
		})
	}
}
