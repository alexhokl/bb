package command

import (
	"fmt"

	"github.com/alexhokl/bb/swagger"
	"github.com/spf13/cobra"
)

// reference: https://developer.atlassian.com/cloud/bitbucket/rest/api-group-deployments/#api-repositories-workspace-repo-slug-environments-post

var createEnvironmentCmd = &cobra.Command{
	Use:     "environment",
	Aliases: []string{"env"},
	Short:   "Create an environment",
	RunE:    runCreateEnvironment,
}

type createEnvironmentOptions struct {
	name           string
	enviromentType string
}

var createEnvironmentOpts createEnvironmentOptions

func init() {
	createCmd.AddCommand(createEnvironmentCmd)

	flags := createEnvironmentCmd.Flags()
	flags.StringVar(&createEnvironmentOpts.name, "name", "", "name of environment")
	flags.StringVar(&createEnvironmentOpts.enviromentType, "environment-type", "", "type of environment (e.g. staging, production)")

	_ = createEnvironmentCmd.MarkFlagRequired("name")
	_ = createEnvironmentCmd.MarkFlagRequired("environment-type")
}

func runCreateEnvironment(_ *cobra.Command, _ []string) error {
	auth, client, err := newAPIClient()
	if err != nil {
		return err
	}

	repo, err := getRepositoryInfoFromCurrentPath()
	if err != nil {
		return err
	}

	environment := swagger.DeploymentEnvironment{
		Name: createEnvironmentOpts.name,
		EnvironmentType: swagger.EnvironmentType{
			Name: createEnvironmentOpts.enviromentType,
		},
	}

	_, _, err = client.DeploymentsApi.CreateEnvironment(
		auth,
		repo.Org,
		repo.Name,
		environment,
	)
	if err != nil {
		return err
	}

	fmt.Println("Environment created successfully")
	return nil
}
