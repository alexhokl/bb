package command

import "testing"

func TestRunListEnvironmentVariables(t *testing.T) {
	tests := []struct {
		name string
		page string
		want string
	}{
		{name: "variables", page: keysVariablesJSON, want: "Key,Value\nTOKEN,\nREGION,asia-east1\n"},
		{name: "none", page: `{"values":[]}`, want: "There are no environment variables configured\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &listEnvironmentVariableOpts)
			listEnvironmentVariableOpts = listEnvironmentVariableOptions{name: "Production"}
			api := keysUseRepo(t)
			api.handleJSON("GET "+keysEnvironmentsPath+"/", keysEnvironmentsJSON)
			api.handleJSON("GET "+keysVariablesPath("{e2}"), tt.page)

			out, err := captureStdout(t, func() error { return runListEnvironmentVariables(nil, nil) })
			if err != nil {
				t.Fatalf("runListEnvironmentVariables() error = %v", err)
			}
			if out != tt.want {
				t.Errorf("output = %q, want %q", out, tt.want)
			}
		})
	}
}

func TestRunListEnvironmentVariablesErrors(t *testing.T) {
	tests := []struct {
		name  string
		env   string
		setup func(*fakeAPI)
	}{
		{name: "unknown environment", env: "QA", setup: func(api *fakeAPI) {
			api.handleJSON("GET "+keysEnvironmentsPath+"/", keysEnvironmentsJSON)
		}},
		{name: "API error", env: "Production", setup: func(api *fakeAPI) {
			api.handleJSON("GET "+keysEnvironmentsPath+"/", keysEnvironmentsJSON)
			api.handleError("GET " + keysVariablesPath("{e2}"))
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &listEnvironmentVariableOpts)
			listEnvironmentVariableOpts = listEnvironmentVariableOptions{name: tt.env}
			api := keysUseRepo(t)
			tt.setup(api)
			if _, err := captureStdout(t, func() error { return runListEnvironmentVariables(nil, nil) }); err == nil {
				t.Error("runListEnvironmentVariables() error = nil, want error")
			}
		})
	}
}
