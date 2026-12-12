package command

import (
	"fmt"

	"github.com/alexhokl/bb/swagger"
	"github.com/spf13/cobra"
)

// reference: https://developer.atlassian.com/cloud/bitbucket/rest/api-group-deployments/#api-repositories-workspace-repo-slug-environments-get

var listEnvironmentCmd = &cobra.Command{
	Use:     "environment",
	Aliases: []string{"environments", "env", "envs"},
	Short:   "List environments",
	RunE:    runListEnvironment,
}

func init() {
	listCmd.AddCommand(listEnvironmentCmd)
}

func runListEnvironment(_ *cobra.Command, _ []string) error {
	auth, client, err := newAPIClient()
	if err != nil {
		return err
	}

	repo, err := getRepositoryInfoFromCurrentPath()
	if err != nil {
		return err
	}

	page, _, err := client.DeploymentsApi.GetEnvironmentsForRepository(
		auth,
		repo.Org,
		repo.Name,
	)
	if err != nil {
		return err
	}

	var environments []swagger.DeploymentEnvironment

	environments = append(environments, page.Values...)

	if len(environments) == 0 {
		fmt.Println("There are no environments.")
		return nil
	}

	fmt.Println("UUID,Name")
	for _, e := range environments {
		fmt.Printf("%s,%s\n", e.Uuid, e.Name)
	}
	return nil
}
