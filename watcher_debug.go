package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Watcher monitors file changes for hot reload
type Watcher struct {
	rootDir    string
	lastMod    map[string]time.Time
	onChange   func(string)
	mu         sync.Mutex
	stopChan   chan bool
	running    bool
}

func NewWatcher(root string, onChange func(string)) *Watcher {
	w := &Watcher{
		rootDir:  root,
		lastMod:  make(map[string]time.Time),
		onChange: onChange,
		stopChan: make(chan bool),
		running:  false,
	}
	w.init()
	return w
}

func (w *Watcher) init() {
	fmt.Println("📂 Scanning files...")
	filepath.Walk(w.rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if !info.IsDir() && !strings.Contains(path, ".git") && !strings.Contains(path, ".exe") {
			w.lastMod[path] = info.ModTime()
			fmt.Printf("  + %s\n", path)
		}
		return nil
	})
	fmt.Printf("✅ Registered %d files\n", len(w.lastMod))
}

func (w *Watcher) Start() {
	fmt.Println("🚀 Starting watcher goroutine...")
	w.running = true
	
	go func() {
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()

		fmt.Println("✅ Watcher goroutine started")
		
		for {
			select {
			case <-w.stopChan:
				fmt.Println("⏹ Watcher stopped")
				w.running = false
				return
			case <-ticker.C:
				if w.running {
					w.check()
				}
			}
		}
	}()
}

func (w *Watcher) check() {
	w.mu.Lock()
	defer w.mu.Unlock()

	currentFiles := make(map[string]time.Time)

	filepath.Walk(w.rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if !info.IsDir() && !strings.Contains(path, ".git") && !strings.Contains(path, ".exe") {
			currentFiles[path] = info.ModTime()

			lastTime, exists := w.lastMod[path]
			if !exists {
				// New file
				rel, _ := filepath.Rel(w.rootDir, path)
				fmt.Printf("🆕 NEW FILE: %s\n", rel)
				w.lastMod[path] = info.ModTime()
			} else if info.ModTime().After(lastTime) {
				// File changed
				rel, _ := filepath.Rel(w.rootDir, path)
				fmt.Printf("📝 CHANGE DETECTED: %s\n", rel)
				if w.onChange != nil {
					w.onChange(rel)
				}
				w.lastMod[path] = info.ModTime()
			}
		}
		return nil
	})

	// Check for deleted files
	for path := range w.lastMod {
		if _, exists := currentFiles[path]; !exists {
			delete(w.lastMod, path)
			fmt.Printf("🗑️ DELETED: %s\n", path)
		}
	}
}

func (w *Watcher) Stop() {
	fmt.Println("Stopping watcher...")
	close(w.stopChan)
}

func (w *Watcher) Status() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return fmt.Sprintf("Watching %d files (running: %v)", len(w.lastMod), w.running)
}

func main() {
	root, _ := os.Getwd()
	
	fmt.Println("╔════════════════════════════════════╗")
	fmt.Println("║   Watcher Debug Mode               ║")
	fmt.Println("╚════════════════════════════════════╝")
	fmt.Println()
	
	w := NewWatcher(root, func(file string) {
		fmt.Printf("🔔 CALLBACK: File changed: %s\n", file)
	})
	
	w.Start()
	
	fmt.Println()
	fmt.Println("Press 'q' to quit")
	fmt.Println()
	
	// Simple input loop
	for {
		fmt.Printf("\033[32m[WATCHER STATUS]\033[0m %s\n", w.Status())
		time.Sleep(1 * time.Second)
	}
}
