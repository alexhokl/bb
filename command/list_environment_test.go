package command

import "testing"

func TestRunListEnvironment(t *testing.T) {
	tests := []struct {
		name string
		page string
		want string
	}{
		{name: "environments", page: keysEnvironmentsJSON, want: "UUID,Name\n{e1},Staging\n{e2},Production\n"},
		{name: "none", page: `{"values":[]}`, want: "There are no environments.\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := keysUseRepo(t)
			api.handleJSON("GET "+keysEnvironmentsPath+"/", tt.page)

			out, err := captureStdout(t, func() error { return runListEnvironment(nil, nil) })
			if err != nil {
				t.Fatalf("runListEnvironment() error = %v", err)
			}
			if out != tt.want {
				t.Errorf("output = %q, want %q", out, tt.want)
			}
		})
	}
}

func TestRunListEnvironmentErrors(t *testing.T) {
	t.Run("API error", func(t *testing.T) {
		api := keysUseRepo(t)
		api.handleError("GET " + keysEnvironmentsPath + "/")
		if _, err := captureStdout(t, func() error { return runListEnvironment(nil, nil) }); err == nil {
			t.Error("runListEnvironment() error = nil, want error")
		}
	})
	t.Run("not a Bitbucket repository", func(t *testing.T) {
		newGitRepo(t, "git@github.com:ws/repo.git")
		useFakeAPI(t)
		if err := runListEnvironment(nil, nil); err == nil {
			t.Error("runListEnvironment() error = nil, want error")
		}
	})
}
