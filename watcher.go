//go:build ignore

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/fsnotify/fsnotify"
)

func main() {
	// Get the project directory
	projectDir, err := os.Getwd()
	if err != nil {
		fmt.Printf("Error getting working directory: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("🔄 Flip Clock - Hot Reload Mode")
	fmt.Printf("📁 Watching: %s\n", projectDir)
	fmt.Println("Press Ctrl+C to stop\n")

	// Create a new watcher
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		fmt.Printf("Error creating watcher: %v\n", err)
		os.Exit(1)
	}
	defer watcher.Close()

	// Watch all .go files and go.mod in the project directory
	files := []string{
		filepath.Join(projectDir, "main.go"),
		filepath.Join(projectDir, "go.mod"),
	}
	for _, file := range files {
		if _, err := os.Stat(file); err == nil {
			watcher.Add(file)
		}
	}

	// Track last modification time to avoid multiple rebuilds
	lastMod := time.Now()
	debounceDuration := 500 * time.Millisecond

	// Build and run the initial version
	cmd := runApp(projectDir)

	// Watch for events
	done := make(chan bool)
	go func() {
		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}
				if event.Op&fsnotify.Write == fsnotify.Write || event.Op&fsnotify.Create == fsnotify.Create {
					// Debounce multiple rapid changes
					if time.Since(lastMod) < debounceDuration {
						continue
					}
					lastMod = time.Now()

					fmt.Printf("\n📝 Change detected: %s\n", event.Name)
					fmt.Println("🔨 Rebuilding...")

					// Kill the running app
					if cmd != nil && cmd.Process != nil {
						cmd.Process.Kill()
						time.Sleep(100 * time.Millisecond) // Give terminal time to reset
					}

					// Rebuild
					buildCmd := exec.Command("go", "build", "-o", "flip-clock.exe", ".")
					buildCmd.Dir = projectDir
					buildCmd.Stdout = os.Stdout
					buildCmd.Stderr = os.Stderr
					if err := buildCmd.Run(); err != nil {
						fmt.Printf("❌ Build failed: %v\n", err)
					} else {
						fmt.Println("✅ Build successful, restarting...")
						cmd = runApp(projectDir)
					}
				}
			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				fmt.Printf("Watcher error: %v\n", err)
			case <-done:
				return
			}
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	<-sigChan

	fmt.Println("\n👋 Stopping hot reload watcher...")
	if cmd != nil && cmd.Process != nil {
		cmd.Process.Kill()
	}
}

func runApp(projectDir string) *exec.Cmd {
	cmd := exec.Command(filepath.Join(projectDir, "flip-clock.exe"))
	cmd.Dir = projectDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	if err := cmd.Start(); err != nil {
		fmt.Printf("Error starting app: %v\n", err)
	} else {
		fmt.Println("🚀 Flip Clock running...\n")
	}
	return cmd
}
