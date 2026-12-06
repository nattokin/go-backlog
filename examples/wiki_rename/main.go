// The wiki_rename command interactively renames wiki pages in a project by replacing
// a prefix of their names.
package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/nattokin/go-backlog"
)

func main() {
	baseURL := os.Getenv("BACKLOG_BASE_URL")
	if baseURL == "" {
		log.Fatalln("You need Backlog base url.")
	}
	apiKey := os.Getenv("BACKLOG_API_KEY")
	if apiKey == "" {
		log.Fatalln("You need Backlog API key.")
	}

	stdin := bufio.NewScanner(os.Stdin)

	projectKey := scanner(stdin, "project name:")

	c, err := backlog.NewClient(baseURL, apiKey)
	if err != nil {
		log.Fatalln(err)
	}

	wikis, err := c.Wiki.List(context.Background(), projectKey)
	if err != nil {
		log.Fatalln(err)
	}

	fmt.Printf("%d Wikis in the project.\n", len(wikis))

	old := scanner(stdin, "search string:")

	// TargetWiki holds the ID and name of a wiki page to be renamed.
	type TargetWiki struct {
		wikiID int
		name   string
	}
	targets := []*TargetWiki{}
	for _, w := range wikis {
		if strings.HasPrefix(w.Name, old) {
			fmt.Printf("wikiID=%d, name=%s\n", w.ID, w.Name)
			targets = append(targets, &TargetWiki{w.ID, w.Name})
		}
	}
	fmt.Printf("%d wiki page(s) matched.\n", len(targets))

	replacement := scanner(stdin, "replacement:")

	for _, t := range targets {
		t.name = strings.Replace(t.name, old, replacement, 1)
		fmt.Printf("wikiID=%d, name=%s\n", t.wikiID, t.name)
	}
	fmt.Printf("%d wiki page(s) will be renamed.\n", len(targets))

	agree := scanner(stdin, "Execution[y/n]:")

	if strings.EqualFold(agree, "y") || strings.EqualFold(agree, "yes") {
		failed := 0
		for _, t := range targets {
			if _, err := c.Wiki.Update(context.Background(), t.wikiID, c.Wiki.Option.WithName(t.name)); err != nil {
				fmt.Fprintf(os.Stderr, "failed to rename wikiID=%d: %v\n", t.wikiID, err)
				failed++
			}
		}
		fmt.Printf("%d of %d wiki page(s) renamed.\n", len(targets)-failed, len(targets))
		if failed > 0 {
			os.Exit(1)
		}
	} else {
		fmt.Println("exit.")
	}
}

// scanner prints msg and returns the first non-empty line read from stdin.
// It exits the program if stdin ends or cannot be read before such a line.
func scanner(stdin *bufio.Scanner, msg string) string {
	s := ""
	for s == "" {
		fmt.Print(msg)
		if !stdin.Scan() {
			if err := stdin.Err(); err != nil {
				log.Fatalf("failed to read input: %v", err)
			}
			log.Fatalln("no input.")
		}
		s = stdin.Text()
	}
	return s
}
