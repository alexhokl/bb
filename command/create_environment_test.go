package command

import (
	"encoding/json"
	"testing"
)

func TestRunCreateEnvironment(t *testing.T) {
	restore(t, &createEnvironmentOpts)
	createEnvironmentOpts = createEnvironmentOptions{name: "QA", enviromentType: "Test"}
	api := keysUseRepo(t)
	api.handleStatus("POST "+keysEnvironmentsPath+"/", 201, `{"uuid":"{e3}","name":"QA"}`)

	out, err := captureStdout(t, func() error { return runCreateEnvironment(nil, nil) })
	if err != nil {
		t.Fatalf("runCreateEnvironment() error = %v", err)
	}
	if out != "Environment created successfully\n" {
		t.Errorf("output = %q", out)
	}

	var body struct {
		Name            string `json:"name"`
		EnvironmentType struct {
			Name string `json:"name"`
		} `json:"environment_type"`
	}
	req := api.lastRequestTo("POST " + keysEnvironmentsPath + "/")
	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		t.Fatalf("decode body %q: %v", req.Body, err)
	}
	if body.Name != "QA" || body.EnvironmentType.Name != "Test" {
		t.Errorf("body = %s", req.Body)
	}
	if req.Auth != "Bearer test-token" {
		t.Errorf("Authorization = %q", req.Auth)
	}
}

func TestRunCreateEnvironmentErrors(t *testing.T) {
	tests := []struct {
		name   string
		origin string
		status int
	}{
		{name: "API error", origin: "git@bitbucket.org:ws/repo.git", status: 500},
		{name: "unauthorised", origin: "git@bitbucket.org:ws/repo.git", status: 401},
		{name: "not a Bitbucket repository", origin: "git@github.com:ws/repo.git"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &createEnvironmentOpts)
			createEnvironmentOpts = createEnvironmentOptions{name: "QA", enviromentType: "Test"}
			newGitRepo(t, tt.origin)
			api := useFakeAPI(t)
			if tt.status != 0 {
				api.handleStatus("POST "+keysEnvironmentsPath+"/", tt.status, `{"type":"error"}`)
			}
			if _, err := captureStdout(t, func() error { return runCreateEnvironment(nil, nil) }); err == nil {
				t.Error("runCreateEnvironment() error = nil, want error")
			}
		})
	}
}
