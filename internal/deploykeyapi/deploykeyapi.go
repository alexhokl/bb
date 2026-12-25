// Package deploykeyapi provides a minimal hand-written client for the
// Bitbucket Cloud access-key (deploy-key) endpoints of repositories and
// projects. The auto-generated swagger client cannot be used for these
// because its models have no key ID (needed to delete a key) and its POST
// methods do not send a request body.
//
// Access keys are read-only SSH keys that belong to a repository or a
// project rather than to a user.
package deploykeyapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// DefaultBaseURL is the base URL of the Bitbucket Cloud API.
const DefaultBaseURL = "https://api.bitbucket.org/2.0"

// Scope selects the owner of the keys: a repository (RepoSlug) or a project
// (ProjectKey) in a workspace. Exactly one of RepoSlug and ProjectKey is set.
type Scope struct {
	Workspace  string
	RepoSlug   string
	ProjectKey string
}

// Validate checks that the scope names a workspace and exactly one of a
// repository or a project.
func (s Scope) Validate() error {
	if s.Workspace == "" {
		return errors.New("workspace is required")
	}
	if s.RepoSlug == "" && s.ProjectKey == "" {
		return errors.New("either a repository slug or a project key is required")
	}
	if s.RepoSlug != "" && s.ProjectKey != "" {
		return errors.New("a repository slug and a project key cannot both be given")
	}
	return nil
}

// String returns a readable name of the scope, e.g. "repository ws/repo".
func (s Scope) String() string {
	if s.ProjectKey != "" {
		return fmt.Sprintf("project %s/%s", s.Workspace, s.ProjectKey)
	}
	return fmt.Sprintf("repository %s/%s", s.Workspace, s.RepoSlug)
}

// path returns the collection path of the keys of the scope.
func (s Scope) path() string {
	if s.ProjectKey != "" {
		return fmt.Sprintf("/workspaces/%s/projects/%s/deploy-keys",
			url.PathEscape(s.Workspace), url.PathEscape(s.ProjectKey))
	}
	return fmt.Sprintf("/repositories/%s/%s/deploy-keys",
		url.PathEscape(s.Workspace), url.PathEscape(s.RepoSlug))
}

// Account is the user who added a key.
type Account struct {
	DisplayName string `json:"display_name,omitempty"`
	Nickname    string `json:"nickname,omitempty"`
}

// DeployKey is an access key of a repository or a project.
type DeployKey struct {
	ID       int        `json:"id"`
	Key      string     `json:"key,omitempty"`
	Label    string     `json:"label,omitempty"`
	Comment  string     `json:"comment,omitempty"`
	AddedOn  *time.Time `json:"added_on,omitempty"`
	LastUsed *time.Time `json:"last_used,omitempty"`
	// Owner is set on repository keys and CreatedBy on project keys.
	Owner     *Account `json:"owner,omitempty"`
	CreatedBy *Account `json:"created_by,omitempty"`
}

// AddedBy returns the display name of the user who added the key, or an
// empty string when it is unknown.
func (k *DeployKey) AddedBy() string {
	for _, a := range []*Account{k.CreatedBy, k.Owner} {
		if a != nil && a.DisplayName != "" {
			return a.DisplayName
		}
	}
	return ""
}

type paginatedDeployKeys struct {
	Values []DeployKey `json:"values,omitempty"`
	Next   string      `json:"next,omitempty"`
}

// Client calls the Bitbucket access-key API.
type Client struct {
	httpClient    *http.Client
	baseURL       string
	authorization string
}

// New returns a Client that sends requests to baseURL, authenticated with
// the given Authorization header.
func New(baseURL, authorization string) *Client {
	return &Client{
		httpClient:    &http.Client{Timeout: 30 * time.Second},
		baseURL:       baseURL,
		authorization: authorization,
	}
}

// List returns all keys of the scope, following pagination.
func (c *Client) List(scope Scope) ([]DeployKey, error) {
	if err := scope.Validate(); err != nil {
		return nil, err
	}
	var out []DeployKey
	for next := c.baseURL + scope.path(); next != ""; {
		var page paginatedDeployKeys
		if err := c.do(http.MethodGet, next, nil, []int{http.StatusOK}, &page); err != nil {
			return nil, err
		}
		out = append(out, page.Values...)
		next = page.Next
	}
	return out, nil
}

// Add adds a public SSH key with a label to the scope.
func (c *Client) Add(scope Scope, label, key string) (*DeployKey, error) {
	if err := scope.Validate(); err != nil {
		return nil, err
	}
	body := map[string]string{"key": key, "label": label}
	var out DeployKey
	if err := c.do(http.MethodPost, c.baseURL+scope.path(), body, []int{http.StatusOK, http.StatusCreated}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes the key with the given ID from the scope.
func (c *Client) Delete(scope Scope, id int) error {
	if err := scope.Validate(); err != nil {
		return err
	}
	u := c.baseURL + scope.path() + "/" + strconv.Itoa(id)
	return c.do(http.MethodDelete, u, nil, []int{http.StatusNoContent, http.StatusOK}, nil)
}

// do sends a request with an optional JSON body, checks the status against
// the expected ones and decodes the response into out when out is not nil.
func (c *Client) do(method, u string, body any, expected []int, out any) error {
	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("failed to marshal request body: %w", err)
		}
		reader = bytes.NewReader(payload)
	}
	req, err := http.NewRequest(method, u, reader)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", c.authorization)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}
	if !containsStatus(expected, resp.StatusCode) {
		return fmt.Errorf("unexpected status %s: %s", resp.Status, string(data))
	}
	if out == nil || len(data) == 0 {
		return nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}
	return nil
}

func containsStatus(statuses []int, status int) bool {
	for _, s := range statuses {
		if s == status {
			return true
		}
	}
	return false
}
