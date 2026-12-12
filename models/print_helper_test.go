package models

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/alexhokl/bb/internal/gpgapi"
	"github.com/alexhokl/bb/swagger"
	"github.com/fatih/color"
)

// captureOutput returns what fn writes to os.Stdout, including what it writes
// with github.com/fatih/color.
func captureOutput(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe() error = %v", err)
	}
	originalStdout, originalColor, originalNoColor := os.Stdout, color.Output, color.NoColor
	os.Stdout, color.Output, color.NoColor = w, w, true
	defer func() {
		os.Stdout, color.Output, color.NoColor = originalStdout, originalColor, originalNoColor
	}()

	done := make(chan string)
	go func() {
		var buf bytes.Buffer
		_, _ = io.Copy(&buf, r)
		done <- buf.String()
	}()

	fn()
	_ = w.Close()
	return <-done
}

func assertOutputContains(t *testing.T, out string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q:\n%s", want, out)
		}
	}
}

func testPullRequest() *swagger.Pullrequest {
	return &swagger.Pullrequest{
		Id:          7,
		Title:       "Add feature",
		UpdatedOn:   time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		Author:      &swagger.Account{DisplayName: "Alex"},
		Source:      &swagger.PullrequestEndpoint{Branch: &swagger.PullRequestBranch{Name: "feature"}},
		Destination: &swagger.PullrequestEndpoint{Branch: &swagger.PullRequestBranch{Name: "main"}},
		Participants: []swagger.Participant{
			{User: &swagger.Account{DisplayName: "Bob"}, Approved: true},
			{User: &swagger.Account{DisplayName: "Carol"}, Approved: false},
		},
	}
}

func TestPrintID(t *testing.T) {
	if out := captureOutput(t, func() { PrintID(testPullRequest()) }); out != "7\n" {
		t.Errorf("PrintID() output = %q, want %q", out, "7\n")
	}
}

func TestPrintOneLiner(t *testing.T) {
	out := captureOutput(t, func() { PrintOneLiner(testPullRequest()) })
	if !strings.HasPrefix(out, "7 Updated:") || !strings.HasSuffix(out, " Alex Add feature\n") {
		t.Errorf("PrintOneLiner() output = %q", out)
	}
}

func TestPrintShortDescription(t *testing.T) {
	tests := []struct {
		name               string
		isIncludeCreatedOn bool
		pr                 func() *swagger.Pullrequest
		want               []string
		notWant            []string
	}{
		{
			name:    "with approvals, without created date",
			pr:      testPullRequest,
			want:    []string{"Add feature", "\tfeature -> main\n", "Approved by Bob", "---\n"},
			notWant: []string{"Created:", "Approved by Carol"},
		},
		{
			name:               "with created date, no approvals",
			isIncludeCreatedOn: true,
			pr: func() *swagger.Pullrequest {
				pr := testPullRequest()
				pr.Participants = nil
				return pr
			},
			want:    []string{"\tCreated:", "\tfeature -> main\n", "---\n"},
			notWant: []string{"Approved by"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := captureOutput(t, func() { PrintShortDescription(tt.pr(), tt.isIncludeCreatedOn) })
			assertOutputContains(t, out, tt.want...)
			for _, s := range tt.notWant {
				if strings.Contains(out, s) {
					t.Errorf("output contains %q:\n%s", s, out)
				}
			}
		})
	}
}

func TestPrintDescription(t *testing.T) {
	if out := captureOutput(t, func() { PrintDescription(testPullRequest()) }); out != "" {
		t.Errorf("PrintDescription() output = %q, want nothing (not implemented)", out)
	}
}

func TestPrintAccount(t *testing.T) {
	tests := []struct {
		name    string
		account *swagger.Account
		want    string
	}{
		{name: "with UUID", account: &swagger.Account{DisplayName: "Alex", Username: "alex", Uuid: "{u1}"}, want: "Alex (alex) {u1}\n"},
		{name: "without UUID", account: &swagger.Account{DisplayName: "Alex", Username: "alex"}, want: "Alex (alex)\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if out := captureOutput(t, func() { PrintAccount(tt.account) }); out != tt.want {
				t.Errorf("PrintAccount() output = %q, want %q", out, tt.want)
			}
		})
	}
}

func TestPrintWorkspaceMembership(t *testing.T) {
	out := captureOutput(t, func() {
		PrintWorkspaceMembership(&swagger.WorkspaceMembership{User: &swagger.Account{DisplayName: "Alex", Username: "alex"}})
		PrintWorkspaceMembership(&swagger.WorkspaceMembership{})
	})
	if out != "Alex (alex)\n" {
		t.Errorf("PrintWorkspaceMembership() output = %q, want only the member with a user", out)
	}
}

func TestPrintUserGroup(t *testing.T) {
	if out := captureOutput(t, func() { PrintUserGroup(&UserGroup{Name: "Developers", Slug: "devs"}) }); out != "Developers (devs)\n" {
		t.Errorf("PrintUserGroup() output = %q", out)
	}
}

func TestPrintGpgAccountKey(t *testing.T) {
	tests := []struct {
		name string
		key  *gpgapi.GpgAccountKey
		want string
	}{
		{name: "full", key: &gpgapi.GpgAccountKey{Fingerprint: "ABCD", KeyID: "1234", Name: "laptop"}, want: "ABCD 1234 [laptop]\n"},
		{name: "fingerprint only", key: &gpgapi.GpgAccountKey{Fingerprint: "ABCD"}, want: "ABCD\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if out := captureOutput(t, func() { PrintGpgAccountKey(tt.key) }); out != tt.want {
				t.Errorf("PrintGpgAccountKey() output = %q, want %q", out, tt.want)
			}
		})
	}
}

func TestPrintSshAccountKey(t *testing.T) {
	tests := []struct {
		name string
		key  *swagger.SshAccountKey
		want string
	}{
		{
			name: "full",
			key:  &swagger.SshAccountKey{Uuid: "{k1}", Comment: "alex@laptop", Label: "work", LastUsed: time.Date(2026, 1, 2, 3, 4, 0, 0, time.UTC)},
			want: "{k1} alex@laptop [work] (last used 2026-01-02 03:04)\n",
		},
		{name: "UUID only", key: &swagger.SshAccountKey{Uuid: "{k1}"}, want: "{k1}\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if out := captureOutput(t, func() { PrintSshAccountKey(tt.key) }); out != tt.want {
				t.Errorf("PrintSshAccountKey() output = %q, want %q", out, tt.want)
			}
		})
	}
}
