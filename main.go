package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"syscall"

	"github.com/BurntSushi/toml"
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
	var cmd *exec.Cmd
	url := bm.URL

	devNull, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to open /dev/null: %v\n", err)
		return
	}
	defer devNull.Close()

	switch runtime.GOOS {
	case "linux", "darwin":
		cmd = exec.Command("xdg-open", url)
		if runtime.GOOS == "darwin" {
			cmd = exec.Command("open", url)
		}
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		cmd.Stdin = devNull
		cmd.Stdout = devNull
		cmd.Stderr = devNull
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	default:
		fmt.Fprintf(os.Stderr, "unsupported operating system: %s\n", runtime.GOOS)
		return
	}

	if err := cmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to open bookmark '%s' (%s): %v\n", bm.Name, url, err)
	} else {
		fmt.Fprintf(os.Stderr, "Opening '%s' (%s) in background...\n", bm.Name, url)
	}
}
