package command

import (
	"net/http"
	"testing"
)

func TestRunDeleteEnvironment(t *testing.T) {
	restore(t, &deleteEnvironmentOpts)
	restore(t, &listEnvironmentVariableOpts)
	deleteEnvironmentOpts = deleteEnvironmentOptions{name: "Production"}
	listEnvironmentVariableOpts = listEnvironmentVariableOptions{}
	api := keysUseRepo(t)
	api.handleJSON("GET "+keysEnvironmentsPath+"/", keysEnvironmentsJSON)
	api.handle("DELETE "+keysEnvironmentsPath+"/{e2}", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	out, err := captureStdout(t, func() error { return runDeleteEnvironment(nil, nil) })
	if err != nil {
		t.Fatalf("runDeleteEnvironment() error = %v", err)
	}
	if out != "Environment deleted successfully\n" {
		t.Errorf("output = %q", out)
	}
	if len(api.requestsTo("DELETE "+keysEnvironmentsPath+"/{e2}")) != 1 {
		t.Errorf("requests = %v, want environment Production ({e2}) deleted", api.keys())
	}
}

func TestRunDeleteEnvironmentErrors(t *testing.T) {
	tests := []struct {
		name  string
		env   string
		setup func(*fakeAPI)
	}{
		{name: "unknown environment", env: "QA", setup: func(api *fakeAPI) {
			api.handleJSON("GET "+keysEnvironmentsPath+"/", keysEnvironmentsJSON)
		}},
		{name: "no environments", env: "QA", setup: func(api *fakeAPI) {
			api.handleJSON("GET "+keysEnvironmentsPath+"/", `{"values":[]}`)
		}},
		{name: "listing fails", env: "Staging", setup: func(api *fakeAPI) {
			api.handleError("GET " + keysEnvironmentsPath + "/")
		}},
		{name: "deleting fails", env: "Staging", setup: func(api *fakeAPI) {
			api.handleJSON("GET "+keysEnvironmentsPath+"/", keysEnvironmentsJSON)
			api.handleError("DELETE " + keysEnvironmentsPath + "/{e1}")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &deleteEnvironmentOpts)
			deleteEnvironmentOpts = deleteEnvironmentOptions{name: tt.env}
			api := keysUseRepo(t)
			tt.setup(api)
			if _, err := captureStdout(t, func() error { return runDeleteEnvironment(nil, nil) }); err == nil {
				t.Error("runDeleteEnvironment() error = nil, want error")
			}
		})
	}
}
