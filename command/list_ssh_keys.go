package command

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/alexhokl/bb/models"
	"github.com/alexhokl/bb/swagger"
	"github.com/spf13/cobra"
)

var listSSHKeysCmd = &cobra.Command{
	Use:     "ssh-keys",
	Aliases: []string{"ssh-key"},
	Short:   "List SSH keys of the current user",
	RunE:    runListSSHKeys,
}

func init() {
	listCmd.AddCommand(listSSHKeysCmd)
}

func runListSSHKeys(_ *cobra.Command, _ []string) error {
	auth, client, err := newAPIClient()
	if err != nil {
		return err
	}

	userUUID, err := getCurrentUserUUID(client, auth)
	if err != nil {
		return err
	}

	page, _, err := client.SshApi.UsersSelectedUserSshKeysGet(auth, userUUID)
	if err != nil {
		return err
	}

	for i := range page.Values {
		models.PrintSshAccountKey(&page.Values[i])
	}
	for nextURL := page.Next; nextURL != ""; {
		next, err := fetchSSHKeyPage(accessToken(auth), nextURL)
		if err != nil {
			return err
		}
		for i := range next.Values {
			models.PrintSshAccountKey(&next.Values[i])
		}
		nextURL = next.Next
	}
	return nil
}

func fetchSSHKeyPage(token, url string) (*swagger.PaginatedSshUserKeys, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call SSH keys API: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("SSH keys API returned status %d: %s", resp.StatusCode, string(body))
	}

	var page swagger.PaginatedSshUserKeys
	if err := json.Unmarshal(body, &page); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}
	return &page, nil
}
