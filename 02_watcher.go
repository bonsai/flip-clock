package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// FileWatcher monitors source file changes
type FileWatcher struct {
	rootDir    string
	lastMod    map[string]time.Time
	onChange   func(string)
	mu         sync.Mutex
	stopChan   chan bool
	running    bool
}

func NewFileWatcher(root string, onChange func(string)) *FileWatcher {
	w := &FileWatcher{
		rootDir:  root,
		lastMod:  make(map[string]time.Time),
		onChange: onChange,
		stopChan: make(chan bool),
		running:  false,
	}
	w.init()
	return w
}

func (w *FileWatcher) init() {
	filepath.Walk(w.rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		// Watch .go and .md files only
		if !info.IsDir() && !strings.Contains(path, ".git") && 
		   (strings.HasSuffix(path, ".go") || strings.HasSuffix(path, ".md")) {
			w.lastMod[path] = info.ModTime()
		}
		return nil
	})
}

func (w *FileWatcher) Start() {
	w.running = true
	
	go func() {
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-w.stopChan:
				w.running = false
				return
			case <-ticker.C:
				w.check()
			}
		}
	}()
}

func (w *FileWatcher) check() {
	w.mu.Lock()
	defer w.mu.Unlock()

	currentFiles := make(map[string]time.Time)

	filepath.Walk(w.rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if !info.IsDir() && !strings.Contains(path, ".git") && 
		   (strings.HasSuffix(path, ".go") || strings.HasSuffix(path, ".md")) {
			currentFiles[path] = info.ModTime()

			lastTime, exists := w.lastMod[path]
			if !exists || info.ModTime().After(lastTime) {
				rel, _ := filepath.Rel(w.rootDir, path)
				if w.onChange != nil {
					w.onChange(rel)
				}
				w.lastMod[path] = info.ModTime()
			}
		}
		return nil
	})

	for path := range w.lastMod {
		if _, exists := currentFiles[path]; !exists {
			delete(w.lastMod, path)
		}
	}
}

func (w *FileWatcher) Stop() {
	close(w.stopChan)
}

func (w *FileWatcher) Status() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	status := "●"
	if !w.running {
		status = "○"
	}
	return fmt.Sprintf("%s Files:%d", status, len(w.lastMod))
}

// ExeViewer monitors .exe files and processes
type ExeViewer struct {
	rootDir   string
	exeFiles  []string
	runningExe map[string]bool
	mu        sync.Mutex
}

func NewExeViewer(root string) *ExeViewer {
	e := &ExeViewer{
		rootDir:   root,
		exeFiles:  []string{},
		runningExe: make(map[string]bool),
	}
	e.scan()
	return e
}

func (e *ExeViewer) scan() {
	e.exeFiles = []string{}
	filepath.Walk(e.rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if !info.IsDir() && strings.HasSuffix(path, ".exe") {
			e.exeFiles = append(e.exeFiles, path)
		}
		return nil
	})
}

func (e *ExeViewer) Refresh() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.scan()
}

func (e *ExeViewer) Status() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return fmt.Sprintf("EXE:%d", len(e.exeFiles))
}

func (e *ExeViewer) GetExeList() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	result := make([]string, len(e.exeFiles))
	copy(result, e.exeFiles)
	return result
}
