package config

import (
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// FileWatcher watches config files for changes and triggers reload callbacks.
// Uses polling (stat-based) to avoid platform-specific fsnotify issues on Windows/Docker.
type FileWatcher struct {
	mu       sync.Mutex
	files    map[string]fileWatch
	interval time.Duration
	stopCh   chan struct{}
}

type fileWatch struct {
	modTime time.Time
	handler func()
}

// NewFileWatcher creates a new config file watcher with the given poll interval.
// Minimum interval in production is 1 second.
func NewFileWatcher(interval time.Duration) *FileWatcher {
	if interval < 100*time.Millisecond {
		interval = 5 * time.Second
	}
	return &FileWatcher{
		files:    make(map[string]fileWatch),
		interval: interval,
		stopCh:   make(chan struct{}),
	}
}

// Watch registers a file path and callback to be invoked when the file changes.
func (w *FileWatcher) Watch(path string, handler func()) error {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return err
	}

	var modTime time.Time
	if info, err := os.Stat(absPath); err == nil {
		modTime = info.ModTime()
	}

	w.mu.Lock()
	w.files[absPath] = fileWatch{
		modTime: modTime,
		handler: handler,
	}
	w.mu.Unlock()

	log.Printf("[ConfigWatcher] Watching: %s", absPath)
	return nil
}

// Start begins polling for file changes.
func (w *FileWatcher) Start() {
	go func() {
		ticker := time.NewTicker(w.interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				w.check()
			case <-w.stopCh:
				return
			}
		}
	}()
	log.Printf("[ConfigWatcher] Started (poll interval: %s)", w.interval)
}

// Stop stops the file watcher.
func (w *FileWatcher) Stop() {
	close(w.stopCh)
}

func (w *FileWatcher) check() {
	w.mu.Lock()
	defer w.mu.Unlock()

	for path, fw := range w.files {
		info, err := os.Stat(path)
		if err != nil {
			continue
		}

		if info.ModTime().After(fw.modTime) {
			log.Printf("[ConfigWatcher] File changed: %s", filepath.Base(path))
			fw.modTime = info.ModTime()
			w.files[path] = fw

			// Call handler outside the stat check to avoid blocking
			go fw.handler()
		}
	}
}
