package command

import (
	"fmt"
	"strings"

	"github.com/alexhokl/helper/authhelper"
	"github.com/spf13/pflag"

	"github.com/alexhokl/bb/internal/deploykeyapi"
)

// deployKeyScopeOptions selects the repository or project owning access keys.
type deployKeyScopeOptions struct {
	workspace  string
	slug       string
	projectKey string
}

// addFlags registers the scope flags on a command.
func (opts *deployKeyScopeOptions) addFlags(flags *pflag.FlagSet) {
	flags.StringVarP(&opts.workspace, "workspace", "w", "", "Workspace slug (defaults to the current repository's workspace)")
	flags.StringVarP(&opts.slug, "slug", "s", "", "Repository slug (defaults to the current repository unless --project-key is given)")
	flags.StringVarP(&opts.projectKey, "project-key", "p", "", "Project key, to manage the access keys of a project instead of a repository")
}

// resolve fills in the workspace (and the repository when no project key is
// given) from the git remote of the current directory.
func (opts *deployKeyScopeOptions) resolve() (deploykeyapi.Scope, error) {
	if opts.projectKey != "" && opts.slug != "" {
		return deploykeyapi.Scope{}, fmt.Errorf("--slug and --project-key cannot both be given")
	}

	if opts.projectKey != "" {
		workspace := opts.workspace
		if workspace == "" {
			repo, err := getRepositoryInfoFromCurrentPath()
			if err != nil {
				return deploykeyapi.Scope{}, err
			}
			workspace = repo.Org
		}
		return deploykeyapi.Scope{Workspace: workspace, ProjectKey: opts.projectKey}, nil
	}

	workspace, slug, err := resolveWorkspaceAndSlug(opts.workspace, opts.slug)
	if err != nil {
		return deploykeyapi.Scope{}, err
	}
	return deploykeyapi.Scope{Workspace: workspace, RepoSlug: slug}, nil
}

// newDeployKeyClient returns an access-key API client authenticated with the
// saved token.
func newDeployKeyClient() (*deploykeyapi.Client, error) {
	savedToken, err := authhelper.LoadTokenFromViper()
	if err != nil {
		return nil, err
	}
	return deploykeyapi.New(deploykeyapi.DefaultBaseURL, savedToken.AccessToken), nil
}

// formatDeployKey returns one tab-separated line describing an access key:
// ID, label, comment, added time, last used time and who added it.
func formatDeployKey(k *deploykeyapi.DeployKey) string {
	const layout = "2006-01-02 15:04"
	addedOn, lastUsed := "-", "never used"
	if k.AddedOn != nil && !k.AddedOn.IsZero() {
		addedOn = k.AddedOn.Format(layout)
	}
	if k.LastUsed != nil && !k.LastUsed.IsZero() {
		lastUsed = "last used " + k.LastUsed.Format(layout)
	}
	fields := []string{
		fmt.Sprintf("%d", k.ID),
		orDash(k.Label),
		orDash(k.Comment),
		"added " + addedOn,
		lastUsed,
		"by " + orDash(k.AddedBy()),
	}
	return strings.Join(fields, "\t")
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
