package command

import (
	"context"
	"os"
	"testing"

	"github.com/alexhokl/bb/models"
	"github.com/alexhokl/bb/swagger"
)

// prNewClient returns the API client and context used by the commands,
// pointed at the fake API.
func prNewClient(t *testing.T) (context.Context, *swagger.APIClient) {
	t.Helper()
	auth, client, err := newAPIClient()
	if err != nil {
		t.Fatalf("newAPIClient() error = %v", err)
	}
	return auth, client
}

var prRepo = &models.Repository{Org: "ws", Name: "repo"}

const prEnvironmentsPath = "/2.0/repositories/ws/repo/environments/"

func TestGetUUIDFromEnvironmentName(t *testing.T) {
	tests := []struct {
		name     string
		response string
		envName  string
		want     string
		wantErr  bool
	}{
		{name: "found", response: `{"values":[{"uuid":"{e-1}","name":"Staging"},{"uuid":"{e-2}","name":"Production"}]}`, envName: "Production", want: "{e-2}"},
		{name: "not found", response: `{"values":[{"uuid":"{e-1}","name":"Staging"}]}`, envName: "Production", wantErr: true},
		{name: "no environments", response: `{"values":[]}`, envName: "Production", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := useFakeAPI(t)
			api.handleJSON("GET "+prEnvironmentsPath, tt.response)
			auth, client := prNewClient(t)

			got, err := getUUIDFromEnvironmentName(prRepo, client, auth, tt.envName)
			if (err != nil) != tt.wantErr {
				t.Fatalf("getUUIDFromEnvironmentName() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("getUUIDFromEnvironmentName() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGetUUIDFromEnvironmentNameAPIError(t *testing.T) {
	api := useFakeAPI(t)
	api.handleError("GET " + prEnvironmentsPath)
	auth, client := prNewClient(t)
	if _, err := getUUIDFromEnvironmentName(prRepo, client, auth, "Staging"); err == nil {
		t.Error("getUUIDFromEnvironmentName() error = nil, want error")
	}
}

const prVariablesPath = "/2.0/repositories/ws/repo/deployments_config/environments/{e-1}/variables"

func TestGetUUIDFromEnvironmentVariableKey(t *testing.T) {
	tests := []struct {
		name     string
		response string
		key      string
		want     string
		wantErr  bool
	}{
		{name: "found", response: `{"values":[{"uuid":"{v-1}","key":"A"},{"uuid":"{v-2}","key":"B"}]}`, key: "B", want: "{v-2}"},
		{name: "not found", response: `{"values":[{"uuid":"{v-1}","key":"A"}]}`, key: "B", wantErr: true},
		{name: "no variables", response: `{"values":[]}`, key: "B", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := useFakeAPI(t)
			api.handleJSON("GET "+prVariablesPath, tt.response)
			auth, client := prNewClient(t)

			got, err := getUUIDFromEnvironmentVariableKey(prRepo, client, auth, "{e-1}", tt.key)
			if (err != nil) != tt.wantErr {
				t.Fatalf("getUUIDFromEnvironmentVariableKey() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("getUUIDFromEnvironmentVariableKey() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGetUUIDFromEnvironmentVariableKeyAPIError(t *testing.T) {
	api := useFakeAPI(t)
	api.handleError("GET " + prVariablesPath)
	auth, client := prNewClient(t)
	if _, err := getUUIDFromEnvironmentVariableKey(prRepo, client, auth, "{e-1}", "A"); err == nil {
		t.Error("getUUIDFromEnvironmentVariableKey() error = nil, want error")
	}
}

func TestGetCurrentUserUUID(t *testing.T) {
	tests := []struct {
		name     string
		response string
		status   int
		want     string
		wantErr  bool
	}{
		{name: "found", response: `{"uuid":"{u-1}","display_name":"Alex"}`, status: 200, want: "{u-1}"},
		{name: "no UUID", response: `{"display_name":"Alex"}`, status: 200, wantErr: true},
		{name: "API error", response: `{"type":"error"}`, status: 500, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := useFakeAPI(t)
			api.handleStatus("GET /2.0/user", tt.status, tt.response)
			auth, client := prNewClient(t)

			got, err := getCurrentUserUUID(client, auth)
			if (err != nil) != tt.wantErr {
				t.Fatalf("getCurrentUserUUID() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("getCurrentUserUUID() = %q, want %q", got, tt.want)
			}
		})
	}
}

// prSetStdin replaces os.Stdin with f for the duration of the test.
func prSetStdin(t *testing.T, f *os.File) {
	t.Helper()
	original := os.Stdin
	os.Stdin = f
	t.Cleanup(func() { os.Stdin = original })
}

func TestReadStdinIfPiped(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	prSetStdin(t, r)
	_, _ = w.WriteString("  ssh-ed25519 AAAA key\n\n")
	_ = w.Close()

	got, err := readStdinIfPiped()
	if err != nil {
		t.Fatalf("readStdinIfPiped() error = %v", err)
	}
	if got != "ssh-ed25519 AAAA key" {
		t.Errorf("readStdinIfPiped() = %q, want the trimmed input", got)
	}
}

func TestReadStdinIfPipedTerminal(t *testing.T) {
	// /dev/null is a character device, like a terminal, so nothing is read.
	devNull, err := os.Open(os.DevNull)
	if err != nil {
		t.Skipf("cannot open %s: %v", os.DevNull, err)
	}
	t.Cleanup(func() { _ = devNull.Close() })
	prSetStdin(t, devNull)

	got, err := readStdinIfPiped()
	if err != nil || got != "" {
		t.Errorf("readStdinIfPiped() = %q, %v, want empty and no error", got, err)
	}
}

func TestReadStdinIfPipedClosed(t *testing.T) {
	r, _, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	_ = r.Close()
	prSetStdin(t, r)

	if _, err := readStdinIfPiped(); err == nil {
		t.Error("readStdinIfPiped() on a closed stdin: error = nil, want error")
	}
}

func TestAccessToken(t *testing.T) {
	useFakeAPI(t)
	auth, _ := prNewClient(t)
	if got := accessToken(auth); got != "test-token" {
		t.Errorf("accessToken() = %q, want test-token", got)
	}
	if got := accessToken(context.Background()); got != "" {
		t.Errorf("accessToken(no token) = %q, want empty", got)
	}
}
