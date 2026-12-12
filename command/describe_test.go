package command

import (
	"strings"
	"testing"
)

const activitiesJSON = `{"values":[
	{"comment":{"content":{"raw":"Please rename"},"user":{"display_name":"Bob"},"updated_on":"2026-01-02T03:04:05Z"}},
	{"update":{"author":{"display_name":"Alex"},"date":"2026-01-02T04:00:00Z","source":{"commit":{"hash":"abc123"}}}},
	{"update":{"author":{"display_name":"Alex"},"date":"2026-01-01T00:00:00Z","source":{"commit":{"hash":"first"}}}}
]}`

func TestRunDescribe(t *testing.T) {
	restore(t, &describeOpts)
	describeOpts = describeOptions{idOptions: idOptions{id: 7}}
	prNewRepoWithRemote(t)
	api := useFakeAPI(t)
	api.handleJSON("GET "+prPath, prFullJSON)
	api.handleJSON("GET "+prPath+"/activity", activitiesJSON)

	out, err := prCaptureOutput(t, func() error { return runDescribe(nil, nil) })
	if err != nil {
		t.Fatalf("runDescribe() error = %v", err)
	}
	assertContains(t, out, "Add feature", "feature -> main", "---",
		"Comment by Bob", "Please rename", "Commit made by Alex", "abc123", "Diff:")
	if strings.Contains(out, "first") {
		t.Errorf("the last activity should be dropped:\n%s", out)
	}
}

func TestRunDescribeErrors(t *testing.T) {
	tests := []struct {
		name  string
		id    int32
		setup func(*fakeAPI)
	}{
		{name: "invalid ID", id: 0},
		{name: "pull request fails", id: 7, setup: func(api *fakeAPI) { api.handleError("GET " + prPath) }},
		{name: "activity fails", id: 7, setup: func(api *fakeAPI) {
			api.handleJSON("GET "+prPath, prFullJSON)
			api.handleError("GET " + prPath + "/activity")
		}},
		{name: "activity is not JSON", id: 7, setup: func(api *fakeAPI) {
			api.handleJSON("GET "+prPath, prFullJSON)
			api.handleJSON("GET "+prPath+"/activity", `not json`)
		}},
		{name: "no activity", id: 7, setup: func(api *fakeAPI) {
			api.handleJSON("GET "+prPath, prFullJSON)
			api.handleJSON("GET "+prPath+"/activity", `{"values":[]}`)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &describeOpts)
			describeOpts = describeOptions{idOptions: idOptions{id: tt.id}}
			prNewRepoWithRemote(t)
			api := useFakeAPI(t)
			if tt.setup != nil {
				tt.setup(api)
			}
			out, err := prCaptureOutput(t, func() error { return runDescribe(nil, nil) })
			if tt.name == "no activity" {
				// A pull request without activity is described, not an error.
				if err != nil {
					t.Errorf("runDescribe() error = %v, want nil", err)
				}
				assertContains(t, out, "Add feature")
				return
			}
			if err == nil {
				t.Error("runDescribe() error = nil, want error")
			}
		})
	}
}
