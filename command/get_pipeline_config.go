package command

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/alexhokl/helper/authhelper"
	"github.com/spf13/cobra"

	"github.com/alexhokl/bb/internal/pipelineapi"
	"github.com/alexhokl/bb/swagger"
)

// reference: https://developer.atlassian.com/cloud/bitbucket/rest/api-group-pipelines/#api-repositories-workspace-repo-slug-pipelines-config-get

type getPipelineConfigOptions struct {
	workspace string
	slug      string
	format    string
}

var getPipelineConfigOpts getPipelineConfigOptions

func (opts *getPipelineConfigOptions) validate() error {
	return validatePipelineFormat(opts.format)
}

// pipelineConfigJSON is the JSON output of a repository's Pipelines
// configuration.
type pipelineConfigJSON struct {
	Workspace string `json:"workspace"`
	Slug      string `json:"slug"`
	Enabled   bool   `json:"enabled"`
}

var getPipelineConfigCmd = &cobra.Command{
	Use:     "pipeline-config",
	Aliases: []string{"plc"},
	Short:   "Show whether Pipelines is enabled in a repository",
	RunE:    runGetPipelineConfig,
}

func init() {
	getCmd.AddCommand(getPipelineConfigCmd)
	flags := getPipelineConfigCmd.Flags()
	flags.StringVarP(&getPipelineConfigOpts.workspace, "workspace", "w", "", "Workspace slug (defaults to the current repository's workspace)")
	flags.StringVarP(&getPipelineConfigOpts.slug, "slug", "s", "", "Repository slug (defaults to the current repository)")
	flags.StringVarP(&getPipelineConfigOpts.format, "format", "f", pipelineFormatText, "Output format (text or json)")
}

func runGetPipelineConfig(_ *cobra.Command, _ []string) error {
	if err := getPipelineConfigOpts.validate(); err != nil {
		return err
	}

	workspace, slug, err := resolveWorkspaceAndSlug(getPipelineConfigOpts.workspace, getPipelineConfigOpts.slug)
	if err != nil {
		return err
	}
	client, err := newPipelineClient()
	if err != nil {
		return err
	}

	cfg, err := client.GetConfig(workspace, slug)
	if errors.Is(err, pipelineapi.ErrNotFound) {
		// a repository where Pipelines has never been set up has no
		// configuration yet, and Bitbucket answers 404 as it does for a
		// repository that does not exist
		if err := checkRepositoryExists(workspace, slug); err != nil {
			return err
		}
		return printPipelineConfig(workspace, slug, false, getPipelineConfigOpts.format)
	}
	if err != nil {
		return fmt.Errorf("failed to get Pipelines configuration of %s/%s: %w", workspace, slug, err)
	}
	return printPipelineConfig(workspace, slug, cfg.Enabled, getPipelineConfigOpts.format)
}

// printPipelineConfig prints whether Pipelines is enabled in a repository.
func printPipelineConfig(workspace, slug string, enabled bool, format string) error {
	if format == pipelineFormatJSON {
		output, err := json.MarshalIndent(pipelineConfigJSON{Workspace: workspace, Slug: slug, Enabled: enabled}, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal Pipelines configuration: %w", err)
		}
		fmt.Println(string(output))
		return nil
	}
	fmt.Printf("%s/%s: Pipelines %s\n", workspace, slug, enabledText(enabled))
	return nil
}

// checkRepositoryExists returns an error unless the repository exists and
// is visible to the saved token.
func checkRepositoryExists(workspace, slug string) error {
	savedToken, err := authhelper.LoadTokenFromViper()
	if err != nil {
		return err
	}
	auth := context.WithValue(context.Background(), swagger.ContextAccessToken, savedToken.AccessToken)
	client := swagger.NewAPIClient(swagger.NewConfiguration())
	_, resp, err := client.RepositoriesApi.RepositoriesWorkspaceRepoSlugGet(auth, slug, workspace)
	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("repository %s/%s not found", workspace, slug)
	}
	if err != nil {
		return fmt.Errorf("failed to get repository %s/%s: %w", workspace, slug, err)
	}
	return nil
}

func enabledText(enabled bool) string {
	if enabled {
		return "enabled"
	}
	return "disabled"
}
