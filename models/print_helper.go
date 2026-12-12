package models

import (
	"fmt"

	"github.com/alexhokl/bb/swagger"
	"github.com/alexhokl/helper/datetime"
	"github.com/fatih/color"
)

// PrintID prints ID of a pull request
func PrintID(pr *swagger.Pullrequest) {
	fmt.Printf("%d\n", pr.Id)
}

// PrintShortDescription prints a short description of the specified pull request
func PrintShortDescription(pr *swagger.Pullrequest, isIncludeCreatedOn bool) {
	PrintOneLiner(pr)

	if isIncludeCreatedOn {
		_, _ = color.New(color.FgGreen).Printf("\tCreated:%s\n", datetime.GetLocalDateTimeString(&pr.UpdatedOn))
	}

	_, _ = color.New(color.FgMagenta).Printf("\t%s",
		pr.Source.Branch.Name)
	fmt.Printf(" -> ")
	_, _ = color.New(color.FgYellow).Printf("%s\n",
		pr.Destination.Branch.Name)

	approveStr := ""
	for _, reviewer := range pr.Participants {
		if reviewer.Approved {
			approveStr = fmt.Sprintf("%s\n\tApproved by %s", approveStr, reviewer.User.DisplayName)
		}
	}
	if approveStr != "" {
		_, _ = color.New(color.FgBlue).Println(approveStr)
	}
	fmt.Println("---")
}

// PrintOneLiner prints a short description of the specified pull request
func PrintOneLiner(pr *swagger.Pullrequest) {
	fmt.Printf("%d", pr.Id)
	_, _ = color.New(color.FgGreen).Printf(" Updated:%s", datetime.GetLocalDateTimeString(&pr.UpdatedOn))
	_, _ = color.New(color.FgCyan).Printf(" %s", pr.Author.DisplayName)
	fmt.Printf(" %s\n", pr.Title)
}

// PrintDescription prints description of the specified pull request
func PrintDescription(pr *swagger.Pullrequest) {
	// Todo - print description
	// fmt.Printf("Description:\n%s\n", pr.Description)
}

// PrintAccount prints the details of a Bitbucket account
func PrintAccount(a *swagger.Account) {
	_, _ = color.New(color.FgCyan).Printf("%s", a.DisplayName)
	fmt.Printf(" (%s)", a.Username)
	if a.Uuid != "" {
		_, _ = color.New(color.FgGreen).Printf(" %s", a.Uuid)
	}
	fmt.Println()
}

// PrintWorkspaceMembership prints a single workspace membership entry
func PrintWorkspaceMembership(m *swagger.WorkspaceMembership) {
	if m.User != nil {
		PrintAccount(m.User)
	}
}

// PrintUserGroup prints a single workspace user group
func PrintUserGroup(g *UserGroup) {
	_, _ = color.New(color.FgCyan).Printf("%s", g.Name)
	fmt.Printf(" (%s)\n", g.Slug)
}

// ToString returns the description of a comment
func (c Comment) ToString() string {
	return fmt.Sprintf(
		"Comment by %s (%s): %s",
		c.User.DisplayName,
		datetime.GetLocalDateTimeString(&c.UpdatedOn),
		c.Content.Raw)
}

// ToString returns the description of an update
func (c Update) ToString() string {
	return fmt.Sprintf(
		"Commit made by %s (%s): %s",
		c.Author.DisplayName,
		datetime.GetLocalDateTimeString(&c.Date),
		c.Source.Commit.Hash)
}
