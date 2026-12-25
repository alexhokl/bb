package command

import (
	"github.com/alexhokl/bb/internal/gpgapi"
)

// newGpgClient returns a GPG-keys API client bound to the current user.
func newGpgClient() (*gpgapi.Client, error) {
	auth, swaggerClient, err := newAPIClient()
	if err != nil {
		return nil, err
	}

	userUUID, err := getCurrentUserUUID(swaggerClient, auth)
	if err != nil {
		return nil, err
	}
	return gpgapi.New(apiV2URL(), authorizationHeader(auth), userUUID), nil
}
