package command

import (
	"net/http"
	"testing"
)

const keysVariablesJSON = `{"values":[
	{"uuid":"{v1}","key":"TOKEN","value":"","secured":true},
	{"uuid":"{v2}","key":"REGION","value":"asia-east1"}
]}`

func TestRunDeleteEnvironmentVariable(t *testing.T) {
	restore(t, &deleteEnvironmentVariableOpts)
	deleteEnvironmentVariableOpts = deleteEnvironmentVariableOptions{name: "Production", key: "REGION"}
	api := keysUseRepo(t)
	api.handleJSON("GET "+keysEnvironmentsPath+"/", keysEnvironmentsJSON)
	api.handleJSON("GET "+keysVariablesPath("{e2}"), keysVariablesJSON)
	api.handle("DELETE "+keysVariablesPath("{e2}")+"/{v2}", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	out, err := captureStdout(t, func() error { return runDeleteEnvironmentVariable(nil, nil) })
	if err != nil {
		t.Fatalf("runDeleteEnvironmentVariable() error = %v", err)
	}
	assertContains(t, out, "[REGION]", "[Production]")
	if len(api.requestsTo("DELETE "+keysVariablesPath("{e2}")+"/{v2}")) != 1 {
		t.Errorf("requests = %v, want variable REGION ({v2}) deleted", api.keys())
	}
}

func TestRunDeleteEnvironmentVariableErrors(t *testing.T) {
	environments := func(api *fakeAPI) {
		api.handleJSON("GET "+keysEnvironmentsPath+"/", keysEnvironmentsJSON)
	}
	tests := []struct {
		name  string
		opts  deleteEnvironmentVariableOptions
		setup func(*fakeAPI)
	}{
		{name: "unknown environment", opts: deleteEnvironmentVariableOptions{name: "QA", key: "REGION"}, setup: environments},
		{name: "unknown key", opts: deleteEnvironmentVariableOptions{name: "Production", key: "MISSING"}, setup: func(api *fakeAPI) {
			environments(api)
			api.handleJSON("GET "+keysVariablesPath("{e2}"), keysVariablesJSON)
		}},
		{name: "no variables", opts: deleteEnvironmentVariableOptions{name: "Production", key: "REGION"}, setup: func(api *fakeAPI) {
			environments(api)
			api.handleJSON("GET "+keysVariablesPath("{e2}"), `{"values":[]}`)
		}},
		{name: "listing variables fails", opts: deleteEnvironmentVariableOptions{name: "Production", key: "REGION"}, setup: func(api *fakeAPI) {
			environments(api)
			api.handleError("GET " + keysVariablesPath("{e2}"))
		}},
		{name: "deleting fails", opts: deleteEnvironmentVariableOptions{name: "Production", key: "REGION"}, setup: func(api *fakeAPI) {
			environments(api)
			api.handleJSON("GET "+keysVariablesPath("{e2}"), keysVariablesJSON)
			api.handleError("DELETE " + keysVariablesPath("{e2}") + "/{v2}")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &deleteEnvironmentVariableOpts)
			deleteEnvironmentVariableOpts = tt.opts
			api := keysUseRepo(t)
			tt.setup(api)
			if _, err := captureStdout(t, func() error { return runDeleteEnvironmentVariable(nil, nil) }); err == nil {
				t.Error("runDeleteEnvironmentVariable() error = nil, want error")
			}
		})
	}
}
