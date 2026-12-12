package command

import (
	"fmt"
	"os/exec"

	clihelper "github.com/alexhokl/helper/cli"
	"github.com/spf13/cobra"
)

var openCmd = &cobra.Command{
	Use:   "open",
	Short: "Open the web page of the specified pull request in a browser",
	RunE:  runOpen,
}

func init() {
	rootCmd.AddCommand(openCmd)

	flags := openCmd.Flags()
	flags.Int32VarP(&idOpts.id, "id", "i", 0, "Pull request ID")
}

func runOpen(_ *cobra.Command, _ []string) error {
	if err := idOpts.validate(); err != nil {
		return err
	}

	auth, client, err := newAPIClient()
	if err != nil {
		return err
	}

	repo, err := getRepositoryInfoFromCurrentPath()
	if err != nil {
		return err
	}

	pr, _, err := client.PullrequestsApi.RepositoriesWorkspaceRepoSlugPullrequestsPullRequestIdGet(
		auth,
		idOpts.id,
		repo.Name,
		repo.Org,
	)
	if err != nil {
		return err
	}

	cmdName, cmdArgs := clihelper.GetOpenCommand(pr.Links.Html.Href)
	_, errOpen := exec.Command(cmdName, cmdArgs...).Output() // #nosec G204 -- opener binary chosen by clihelper.GetOpenCommand; URL is a single argument
	if errOpen != nil {
		return errOpen
	}

	fmt.Printf("Opened %s in a browser.\n", pr.Links.Html.Href)
	return nil
}
