package command

import (
	"encoding/json"
	"testing"
)

func TestRunCreatePipeline(t *testing.T) {
	tests := []struct {
		name        string
		opts        createPipelineOptions
		wantBranch  string
		wantPattern string
	}{
		{name: "current branch", opts: createPipelineOptions{format: "text", interval: 10}, wantBranch: "main"},
		{name: "given branch and custom pipeline", opts: createPipelineOptions{branch: "release", custom: "deploy", format: "text", interval: 10}, wantBranch: "release", wantPattern: "deploy"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &createPipelineOpts)
			createPipelineOpts = tt.opts
			api := keysUseRepo(t)
			api.handleStatus("POST "+keysPipelinesPath, 201, keysPipelineJSON(42, "{p1}", "PENDING", ""))
			api.handleJSON("GET "+keysPipelinesPath+"{p1}/steps/", keysStepsJSON)

			out, err := captureStdout(t, func() error { return runCreatePipeline(nil, nil) })
			if err != nil {
				t.Fatalf("runCreatePipeline() error = %v", err)
			}
			assertContains(t, out, "Pipeline #42", "PENDING", "Build", "Deploy", "https://bitbucket.org/ws/repo/pipelines/results/42")

			var body struct {
				Target struct {
					Type     string `json:"type"`
					RefType  string `json:"ref_type"`
					RefName  string `json:"ref_name"`
					Selector *struct {
						Type    string `json:"type"`
						Pattern string `json:"pattern"`
					} `json:"selector"`
				} `json:"target"`
			}
			req := api.lastRequestTo("POST " + keysPipelinesPath)
			if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
				t.Fatalf("decode body %q: %v", req.Body, err)
			}
			if body.Target.Type != "pipeline_ref_target" || body.Target.RefType != "branch" || body.Target.RefName != tt.wantBranch {
				t.Errorf("target = %+v, want branch %s", body.Target, tt.wantBranch)
			}
			if tt.wantPattern == "" && body.Target.Selector != nil {
				t.Errorf("selector = %+v, want none", body.Target.Selector)
			}
			if tt.wantPattern != "" && (body.Target.Selector == nil || body.Target.Selector.Type != "custom" || body.Target.Selector.Pattern != tt.wantPattern) {
				t.Errorf("selector = %+v, want custom %s", body.Target.Selector, tt.wantPattern)
			}
			if req.Auth != "Bearer test-token" {
				t.Errorf("Authorization = %q", req.Auth)
			}
		})
	}
}

func TestRunCreatePipelineJSON(t *testing.T) {
	restore(t, &createPipelineOpts)
	createPipelineOpts = createPipelineOptions{format: "json", interval: 10}
	api := keysUseRepo(t)
	api.handleStatus("POST "+keysPipelinesPath, 201, keysPipelineJSON(42, "{p1}", "PENDING", ""))
	api.handleJSON("GET "+keysPipelinesPath+"{p1}/steps/", `{"values":[]}`)

	out, err := captureStdout(t, func() error { return runCreatePipeline(nil, nil) })
	if err != nil {
		t.Fatalf("runCreatePipeline() error = %v", err)
	}
	var got struct {
		BuildNumber int               `json:"build_number"`
		Steps       []json.RawMessage `json:"steps"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, out)
	}
	if got.BuildNumber != 42 || got.Steps == nil || len(got.Steps) != 0 {
		t.Errorf("output = %s, want build 42 with an empty list of steps", out)
	}
}

func TestRunCreatePipelineErrors(t *testing.T) {
	tests := []struct {
		name  string
		opts  createPipelineOptions
		setup func(*fakeAPI)
	}{
		{name: "invalid format", opts: createPipelineOptions{format: "xml"}},
		{name: "start fails", opts: createPipelineOptions{format: "text"}, setup: func(api *fakeAPI) {
			api.handleError("POST " + keysPipelinesPath)
		}},
		{name: "steps fail", opts: createPipelineOptions{format: "text"}, setup: func(api *fakeAPI) {
			api.handleStatus("POST "+keysPipelinesPath, 201, keysPipelineJSON(42, "{p1}", "PENDING", ""))
			api.handleError("GET " + keysPipelinesPath + "{p1}/steps/")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &createPipelineOpts)
			createPipelineOpts = tt.opts
			api := keysUseRepo(t)
			if tt.setup != nil {
				tt.setup(api)
			}
			if _, err := captureStdout(t, func() error { return runCreatePipeline(nil, nil) }); err == nil {
				t.Error("runCreatePipeline() error = nil, want error")
			}
		})
	}
}

func TestRunCreatePipelineNotBitbucketRepository(t *testing.T) {
	restore(t, &createPipelineOpts)
	createPipelineOpts = createPipelineOptions{format: "text"}
	newGitRepo(t, "git@github.com:ws/repo.git")
	useFakeAPI(t)
	if err := runCreatePipeline(nil, nil); err == nil {
		t.Error("runCreatePipeline() error = nil, want error")
	}
}
