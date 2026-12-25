package command

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/alexhokl/helper/authhelper"

	"github.com/alexhokl/bb/swagger"
)

// Environment variables holding an Atlassian API token and the email of the
// Atlassian account it belongs to. When both are set, they are used instead
// of the OAuth token saved by the login command.
const (
	apiEmailEnvironmentVariable = "BB_API_EMAIL"
	apiTokenEnvironmentVariable = "BB_API_TOKEN" // #nosec G101 -- name of a variable, not a credential
)

// apiBaseURL is the scheme and host of the Bitbucket Cloud API used by every
// API call of the commands; paths start with the API version (/2.0 or /1.0).
// Tests point it at a fake server.
var apiBaseURL = "https://api.bitbucket.org"

// apiV2URL returns the base URL of version 2.0 of the Bitbucket Cloud API.
func apiV2URL() string {
	return apiBaseURL + "/2.0"
}

// loadAPIToken returns the API token credentials of the environment, or nil
// when neither variable is set. Setting only one of them is an error, rather
// than silently using the OAuth token.
func loadAPIToken() (*swagger.BasicAuth, error) {
	email, token := os.Getenv(apiEmailEnvironmentVariable), os.Getenv(apiTokenEnvironmentVariable)
	if email == "" && token == "" {
		return nil, nil
	}
	if email == "" || token == "" {
		return nil, fmt.Errorf("%s and %s must be set together", apiEmailEnvironmentVariable, apiTokenEnvironmentVariable)
	}
	return &swagger.BasicAuth{UserName: email, Password: token}, nil
}

// newAuthContext returns a context carrying the API token of the environment
// or, without one, the saved OAuth access token.
func newAuthContext() (context.Context, error) {
	apiToken, err := loadAPIToken()
	if err != nil {
		return nil, err
	}
	if apiToken != nil {
		return context.WithValue(context.Background(), swagger.ContextBasicAuth, *apiToken), nil
	}

	savedToken, err := authhelper.LoadTokenFromViper()
	if err != nil {
		return nil, err
	}
	return context.WithValue(context.Background(), swagger.ContextAccessToken, savedToken.AccessToken), nil
}

// newAPIClient returns a Bitbucket API client and a context carrying the
// credentials, to be passed to every call of the client.
func newAPIClient() (context.Context, *swagger.APIClient, error) {
	auth, err := newAuthContext()
	if err != nil {
		return nil, nil, err
	}
	config := swagger.NewConfiguration()
	config.BasePath = apiV2URL()
	return auth, swagger.NewAPIClient(config), nil
}

// authorizationHeader returns the value of the Authorization header for the
// credentials carried by a context returned by newAPIClient, for API calls
// made without the swagger client.
func authorizationHeader(auth context.Context) string {
	if basic, ok := auth.Value(swagger.ContextBasicAuth).(swagger.BasicAuth); ok {
		return "Basic " + base64.StdEncoding.EncodeToString([]byte(basic.UserName+":"+basic.Password))
	}
	token, _ := auth.Value(swagger.ContextAccessToken).(string)
	return "Bearer " + token
}

// loadAuthorizationHeader returns the value of the Authorization header, for
// commands which do not use the swagger client.
func loadAuthorizationHeader() (string, error) {
	auth, err := newAuthContext()
	if err != nil {
		return "", err
	}
	return authorizationHeader(auth), nil
}

// apiErrorDetail returns the message Bitbucket gave for a failed call of the
// swagger client, whose error only has the HTTP status, or an empty string
// when there is none.
func apiErrorDetail(err error) string {
	var apiErr swagger.GenericSwaggerError
	if !errors.As(err, &apiErr) {
		return ""
	}
	var body struct {
		Message string `json:"message"`
		Error   struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(apiErr.Body(), &body) != nil {
		return ""
	}
	if body.Error.Message != "" {
		return body.Error.Message
	}
	return body.Message
}
