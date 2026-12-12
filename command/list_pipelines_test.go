package command

import (
	"encoding/json"
	"net/url"
	"testing"
)

func TestRunListPipelines(t *testing.T) {
	restore(t, &listPipelinesOpts)
	listPipelinesOpts = listPipelinesOptions{branch: "main", status: "failed", limit: 2, format: "text"}
	api := keysUseRepo(t)
	api.handleJSON("GET "+keysPipelinesPath, `{"values":[`+
		keysPipelineJSON(42, "{p1}", "COMPLETED", "FAILED")+`,`+
		keysPipelineJSON(41, "{p0}", "COMPLETED", "FAILED")+`,`+
		keysPipelineJSON(40, "{p-1}", "COMPLETED", "FAILED")+`]}`)

	out, err := captureStdout(t, func() error { return runListPipelines(nil, nil) })
	if err != nil {
		t.Fatalf("runListPipelines() error = %v", err)
	}
	assertContains(t, out, "#42", "#41", "FAILED", "main", "0123456", "PUSH", "Alex", "1m5s")
	if got := len(keysLines(out)); got != 2 {
		t.Errorf("printed %d pipelines, want the limit of 2:\n%s", got, out)
	}

	query, err := url.ParseQuery(api.lastRequestTo("GET " + keysPipelinesPath).Query)
	if err != nil {
		t.Fatal(err)
	}
	if query.Get("target.branch") != "main" || query.Get("status") != "FAILED" || query.Get("pagelen") != "2" || query.Get("sort") != "-created_on" {
		t.Errorf("query = %v", query)
	}
}

func TestRunListPipelinesEmpty(t *testing.T) {
	tests := []struct {
		format string
		want   string
	}{
		{format: "text", want: "There are no pipelines.\n"},
		{format: "json", want: "[]\n"},
	}
	for _, tt := range tests {
		t.Run(tt.format, func(t *testing.T) {
			restore(t, &listPipelinesOpts)
			listPipelinesOpts = listPipelinesOptions{limit: 10, format: tt.format}
			api := keysUseRepo(t)
			api.handleJSON("GET "+keysPipelinesPath, `{"values":[]}`)

			out, err := captureStdout(t, func() error { return runListPipelines(nil, nil) })
			if err != nil {
				t.Fatalf("runListPipelines() error = %v", err)
			}
			if out != tt.want {
				t.Errorf("output = %q, want %q", out, tt.want)
			}
		})
	}
}

func TestRunListPipelinesJSON(t *testing.T) {
	restore(t, &listPipelinesOpts)
	listPipelinesOpts = listPipelinesOptions{limit: 10, format: "json"}
	api := keysUseRepo(t)
	api.handleJSON("GET "+keysPipelinesPath, `{"values":[`+keysPipelineJSON(42, "{p1}", "COMPLETED", "SUCCESSFUL")+`]}`)

	out, err := captureStdout(t, func() error { return runListPipelines(nil, nil) })
	if err != nil {
		t.Fatalf("runListPipelines() error = %v", err)
	}
	var got []struct {
		BuildNumber int    `json:"build_number"`
		UUID        string `json:"uuid"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, out)
	}
	if len(got) != 1 || got[0].BuildNumber != 42 || got[0].UUID != "{p1}" {
		t.Errorf("output = %s", out)
	}
}

func TestRunListPipelinesErrors(t *testing.T) {
	tests := []struct {
		name     string
		opts     listPipelinesOptions
		apiError bool
	}{
		{name: "invalid limit", opts: listPipelinesOptions{limit: 0, format: "text"}},
		{name: "API error", opts: listPipelinesOptions{limit: 10, format: "text"}, apiError: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &listPipelinesOpts)
			listPipelinesOpts = tt.opts
			api := keysUseRepo(t)
			if tt.apiError {
				api.handleError("GET " + keysPipelinesPath)
			}
			if _, err := captureStdout(t, func() error { return runListPipelines(nil, nil) }); err == nil {
				t.Error("runListPipelines() error = nil, want error")
			}
		})
	}
}
