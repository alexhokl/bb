package command

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"testing"

	"github.com/spf13/viper"
)

const testAPITokenHeader = "Basic bWVAZXhhbXBsZS5jb206YXBpLXRva2Vu" // me@example.com:api-token

func setAPIToken(t *testing.T, email, token string) {
	t.Helper()
	t.Setenv(apiEmailEnvironmentVariable, email)
	t.Setenv(apiTokenEnvironmentVariable, token)
}

func TestLoadAuthorizationHeader(t *testing.T) {
	if want := "Basic " + base64.StdEncoding.EncodeToString([]byte("me@example.com:api-token")); testAPITokenHeader != want {
		t.Fatalf("testAPITokenHeader = %q, want %q", testAPITokenHeader, want)
	}
	tests := []struct {
		name    string
		email   string
		token   string
		want    string
		wantErr bool
	}{
		{name: "OAuth token without API token", want: "Bearer test-token"},
		{name: "API token takes precedence", email: "me@example.com", token: "api-token", want: testAPITokenHeader},
		{name: "email without API token", email: "me@example.com", wantErr: true},
		{name: "API token without email", token: "api-token", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useFakeAPI(t)
			setAPIToken(t, tt.email, tt.token)

			got, err := loadAuthorizationHeader()
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Errorf("loadAuthorizationHeader() = %q, %v, want %q, wantErr %v", got, err, tt.want, tt.wantErr)
			}
			if _, _, err := newAPIClient(); (err != nil) != tt.wantErr {
				t.Errorf("newAPIClient() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestAuthorizationHeaderWithoutCredentials(t *testing.T) {
	if got := authorizationHeader(context.Background()); got != "Bearer " {
		t.Errorf("authorizationHeader() = %q, want a bearer header without token", got)
	}
}

func TestValidateTokenWithAPIToken(t *testing.T) {
	tests := []struct {
		name    string
		email   string
		wantErr bool
	}{
		// viper has no OAuth client or token, so OAuth would fail
		{name: "API token", email: "me@example.com"},
		{name: "API token without email", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetViper(t)
			setAPIToken(t, tt.email, "api-token")
			if err := validateToken(whoamiCmd, nil); (err != nil) != tt.wantErr {
				t.Errorf("validateToken() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// Covers each kind of client: swagger, raw requests and internal packages.
func TestCommandsUseAPIToken(t *testing.T) {
	const groupsPath = "/1.0/groups/ws/"
	const gpgKeysPath = "/2.0/users/" + keysUserUUID + "/gpg-keys"

	api := useFakeAPI(t)
	viper.Reset() // no OAuth token
	setAPIToken(t, "me@example.com", "api-token")
	api.handleJSON("GET "+keysUserPath, keysUserJSON)
	api.handleStatus("POST "+keysSSHKeysPath, 201, `{"uuid":"{k1}"}`)
	api.handleJSON("GET "+keysSSHKeysPath, `{"values":[]}`)
	api.handleJSON("GET "+gpgKeysPath, `{"values":[]}`)
	api.handleJSON("GET "+groupsPath, `[]`)

	restore(t, &createSSHKeyOpts)
	createSSHKeyOpts = createSSHKeyOptions{key: "ssh-ed25519 AAAA"}
	restore(t, &listUserGroupOpts)
	listUserGroupOpts.workspace = "ws"

	for name, run := range map[string]func() error{
		"create ssh-key":   func() error { return runCreateSSHKey(nil, nil) },
		"list ssh-keys":    func() error { return listSSHKeysCmd.RunE(listSSHKeysCmd, nil) },
		"list gpg-keys":    func() error { return listGpgKeysCmd.RunE(listGpgKeysCmd, nil) },
		"list user-groups": func() error { return listUserGroupCmd.RunE(listUserGroupCmd, nil) },
	} {
		if _, err := captureStdout(t, run); err != nil {
			t.Errorf("%s: error = %v", name, err)
		}
	}
	for _, key := range []string{
		"GET " + keysUserPath, "POST " + keysSSHKeysPath, "GET " + keysSSHKeysPath,
		"GET " + gpgKeysPath, "GET " + groupsPath,
	} {
		if got := api.lastRequestTo(key).Auth; got != testAPITokenHeader {
			t.Errorf("%s: Authorization = %q, want the API token", key, got)
		}
	}
}

func TestAPIErrorDetail(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{name: "error object", body: `{"type":"error","error":{"message":"not for OAuth"}}`, want: "not for OAuth"},
		{name: "top-level message", body: `{"message":"no Bitbucket scopes"}`, want: "no Bitbucket scopes"},
		{name: "no message", body: `{}`},
		{name: "not JSON", body: `<html>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := useFakeAPI(t)
			api.handleStatus("GET "+keysUserPath, 403, tt.body)
			_, err := captureStdout(t, func() error { return runWhoami(nil, nil) })
			if err == nil {
				t.Fatal("runWhoami() error = nil, want error")
			}
			if got := apiErrorDetail(fmt.Errorf("wrapped: %w", err)); got != tt.want {
				t.Errorf("apiErrorDetail() = %q, want %q", got, tt.want)
			}
		})
	}
	if got := apiErrorDetail(errors.New("other")); got != "" {
		t.Errorf("apiErrorDetail(other error) = %q, want empty", got)
	}
}
