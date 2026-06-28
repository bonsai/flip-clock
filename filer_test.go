package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Filer displays IDE-style file tree
type Filer struct {
	rootDir    string
	selected   int
	files      []string
	scrollOffset int
}

func NewFiler(root string) *Filer {
	f := &Filer{
		rootDir: root,
		selected: 0,
	}
	f.scanFiles()
	return f
}

func (f *Filer) scanFiles() {
	f.files = []string{}
	filepath.Walk(f.rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(f.rootDir, path)
		if !strings.Contains(rel, ".git") && !strings.HasSuffix(rel, ".exe") {
			f.files = append(f.files, rel)
		}
		return nil
	})
}

func (f *Filer) Draw(width, height int) {
	fmt.Print("┌─ Filer " + strings.Repeat("─", width-8) + "┐\n")
	
	maxItems := height - 2
	start := f.scrollOffset
	if start > len(f.files)-maxItems {
		start = len(f.files) - maxItems
	}
	if start < 0 {
		start = 0
	}
	
	for i := start; i < len(f.files) && i < start+maxItems; i++ {
		file := f.files[i]
		prefix := "  "
		if i == f.selected {
			prefix = "► "
		}
		
		// Add tree indentation
		depth := strings.Count(file, string(filepath.Separator))
		indent := ""
		if depth > 0 {
			indent = strings.Repeat("│  ", depth-1) + "├─ "
		}
		
		line := fmt.Sprintf("%s%s", prefix, indent+filepath.Base(file))
		if len(line) > width-2 {
			line = line[:width-5] + "..."
		}
		fmt.Printf("│%-"+fmt.Sprint(width-2)+"s│\n", line)
	}
	
	// Fill empty space
	for i := len(f.files) - start; i < maxItems; i++ {
		fmt.Printf("│%"+fmt.Sprint(width-1)+"s│\n", "")
	}
	
	fmt.Println("└" + strings.Repeat("─", width-1) + "┘")
}

func (f *Filer) Up() {
	if f.selected > 0 {
		f.selected--
		if f.selected < f.scrollOffset {
			f.scrollOffset = f.selected
		}
	}
}

func (f *Filer) Down() {
	if f.selected < len(f.files)-1 {
		f.selected++
		if f.selected >= f.scrollOffset + 15 {
			f.scrollOffset = f.selected - 14
		}
	}
}

func main() {
	root, _ := os.Getwd()
	filer := NewFiler(root)
	
	fmt.Print("\033[2J\033[H")
	fmt.Println("📁 Filer Test Mode - Press 'q' to quit")
	fmt.Println()
	
	for {
		filer.Draw(40, 20)
		fmt.Printf("\nSelected: %d/%d\n", filer.selected+1, len(filer.files))
		time.Sleep(100 * time.Millisecond)
	}
}
