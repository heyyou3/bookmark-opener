package main

import (
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
	"github.com/pkg/browser"
)

type Bookmarks struct {
	Bookmarks []Bookmark `toml:"bookmarks"`
}

type Bookmark struct {
	Name        string `toml:"name"`
	URL         string `toml:"url"`
	Description string `toml:"description,omitempty"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: bmo <bookmarks.toml>\n")
		os.Exit(1)
	}
	tomlFilePath := os.Args[1]

	var bookmarks Bookmarks
	if _, err := toml.DecodeFile(tomlFilePath, &bookmarks); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading bookmarks file '%s': %v\n", tomlFilePath, err)
		os.Exit(1)
	}

	selectedBookmark, err := RunTUI(bookmarks.Bookmarks)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Alas, there's been an error: %v\n", err)
		os.Exit(1)
	}

	if selectedBookmark != nil {
		openBookmark(selectedBookmark)
	}
}

func openBookmark(bm *Bookmark) {
	url := bm.URL

	if err := browser.OpenURL(url); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to open bookmark '%s' (%s): %v\n", bm.Name, url, err)
	} else {
		fmt.Fprintf(os.Stderr, "Opening '%s' (%s) in background...\n", bm.Name, url)
	}
}
