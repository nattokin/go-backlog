package backlog_test

import (
	"context"
	"fmt"

	backlog "github.com/nattokin/go-backlog"
)

func ExampleTeamService_List() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	teams, err := c.Team.List(context.Background())
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Name: %s\n", teams[0].ID, teams[0].Name)
	// Output:
	// ID: 1, Name: test
}

func ExampleTeamService_All() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	seq, err := c.Team.All(context.Background(), 100)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	for team, err := range seq {
		if err != nil {
			fmt.Println("error:", err)
			return
		}
		fmt.Println(team.Name)
	}
	// Output:
	// test
	// test2
}

func ExampleTeamService_One() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	team, err := c.Team.One(context.Background(), 1)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Name: %s, Members: %d\n", team.ID, team.Name, len(team.Members))
	// Output:
	// ID: 1, Name: test, Members: 1
}

func ExampleTeamService_Icon() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	icon, err := c.Team.Icon(context.Background(), 1)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer icon.Body.Close()

	fmt.Printf("ContentType: %s, FileName: %s\n", icon.ContentType, icon.Filename)
	// Output:
	// ContentType: image/png, FileName: team.png
}
