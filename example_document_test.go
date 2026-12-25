package backlog_test

import (
	"context"
	"fmt"
	"strings"

	backlog "github.com/nattokin/go-backlog"
)

func ExampleDocumentService_List() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	documents, err := c.Document.List(context.Background(), c.Document.Option.WithKeyword("hello"))
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %s, Title: %s\n", documents[0].ID, documents[0].Title)
	// Output:
	// ID: 01939983409c79d5a06a49859789e38f, Title: Hello
}

func ExampleDocumentService_All() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	seq, err := c.Document.All(context.Background(), 100)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	for document, err := range seq {
		if err != nil {
			fmt.Println("error:", err)
			return
		}
		fmt.Println(document.Title)
	}
	// Output:
	// Hello
	// top
}

func ExampleDocumentService_Count() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	count, err := c.Document.Count(context.Background(), "TEST")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("Count:", count)
	// Output:
	// Count: 11
}

func ExampleDocumentService_Tree() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	tree, err := c.Document.Tree(context.Background(), "TEST")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Root: %s, First: %s\n", tree.ActiveTree.ID, tree.ActiveTree.Children[0].Name)
	// Output:
	// Root: Active, First: local test
}

func ExampleDocumentService_One() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	document, err := c.Document.One(context.Background(), "0193b335c62173de9547bab5dd0b5324")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Title: %s, Plain: %s\n", document.Title, document.Plain)
	// Output:
	// Title: top, Plain: hello
}

func ExampleDocumentService_Create() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	document, err := c.Document.Create(context.Background(), 1,
		c.Document.Option.WithTitle("document title"),
		c.Document.Option.WithContent("document content"),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %s, Title: %s\n", document.ID, document.Title)
	// Output:
	// ID: 019b4e27b88b7cc4ae16d72c3de62299, Title: document title
}

func ExampleDocumentService_Update() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	document, err := c.Document.Update(context.Background(), "019b4e27b88b7cc4ae16d72c3de62299", c.Document.Option.WithTitle("Updated title"))
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Title: %s\n", document.Title)
	// Output:
	// Title: Updated title
}

func ExampleDocumentService_UpdateContent() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	result, err := c.Document.UpdateContent(context.Background(), "019b4e27b88b7cc4ae16d72c3de62299", "# head\n\nUpdated document content")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Updated: %t\n", result.Code == "")
	// Output:
	// Updated: true
}

func ExampleDocumentService_Delete() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	document, err := c.Document.Delete(context.Background(), "019b4e27b88b7cc4ae16d72c3de62299")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %s\n", document.ID)
	// Output:
	// ID: 019b4e27b88b7cc4ae16d72c3de62299
}

func ExampleDocumentAttachmentService_Add() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	attachment, err := c.Document.Attachment.Add(context.Background(), "0193b335c62173de9547bab5dd0b5324", "test.png", strings.NewReader("PNG"))
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Name: %s\n", attachment.ID, attachment.Name)
	// Output:
	// ID: 22067, Name: test.png
}

func ExampleDocumentAttachmentService_Download() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	file, err := c.Document.Attachment.Download(context.Background(), "0193b335c62173de9547bab5dd0b5324", 22067)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer file.Body.Close()
	fmt.Printf("ContentType: %s, FileName: %s\n", file.ContentType, file.Filename)
	// Output:
	// ContentType: image/png, FileName: test.png
}

func ExampleDocumentCommentService_List() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	comments, err := c.Document.Comment.List(context.Background(), "0193b335c62173de9547bab5dd0b5324")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Comment: %s, Replies: %d\n", comments[0].Plain, len(comments[0].Replies))
	// Output:
	// Comment: What's this?, Replies: 1
}

func ExampleDocumentTagService_Add() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	tags, err := c.Document.Tag.Add(context.Background(), "0193b335c62173de9547bab5dd0b5324", []string{"tag1", "tag2"})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Tags: %s, %s\n", tags[0].Name, tags[1].Name)
	// Output:
	// Tags: tag1, tag2
}

func ExampleDocumentTagService_Remove() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	err = c.Document.Tag.Remove(context.Background(), "0193b335c62173de9547bab5dd0b5324", []string{"tag1"})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("ok")
	// Output:
	// ok
}
