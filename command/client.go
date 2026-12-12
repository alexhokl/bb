package command

import (
	"context"

	"github.com/alexhokl/bb/swagger"
	"github.com/alexhokl/helper/authhelper"
)

// apiBaseURL is the scheme and host of the Bitbucket Cloud API used by every
// API call of the commands; paths start with the API version (/2.0 or /1.0).
// Tests point it at a fake server.
var apiBaseURL = "https://api.bitbucket.org"

// apiV2URL returns the base URL of version 2.0 of the Bitbucket Cloud API.
func apiV2URL() string {
	return apiBaseURL + "/2.0"
}

// newAPIClient returns a Bitbucket API client and a context carrying the
// saved access token, to be passed to every call of the client.
func newAPIClient() (context.Context, *swagger.APIClient, error) {
	savedToken, err := authhelper.LoadTokenFromViper()
	if err != nil {
		return nil, nil, err
	}
	auth := context.WithValue(context.Background(), swagger.ContextAccessToken, savedToken.AccessToken)
	config := swagger.NewConfiguration()
	config.BasePath = apiV2URL()
	return auth, swagger.NewAPIClient(config), nil
}

// accessToken returns the access token carried by a context returned by
// newAPIClient, for API calls made without the swagger client.
func accessToken(auth context.Context) string {
	token, _ := auth.Value(swagger.ContextAccessToken).(string)
	return token
}
