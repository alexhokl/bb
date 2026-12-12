package command

import (
	"github.com/alexhokl/bb/models"
	"github.com/spf13/cobra"
)

var whoamiCmd = &cobra.Command{
	Use:   "whoami",
	Short: "Show the current authenticated user",
	RunE:  runWhoami,
}

func init() {
	rootCmd.AddCommand(whoamiCmd)
}

func runWhoami(_ *cobra.Command, _ []string) error {
	auth, client, err := newAPIClient()
	if err != nil {
		return err
	}

	account, _, err := client.UsersApi.UserGet(auth)
	if err != nil {
		return err
	}

	models.PrintAccount(&account)
	return nil
}
