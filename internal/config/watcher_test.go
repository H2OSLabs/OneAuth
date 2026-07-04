package config

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestFileWatcher_DetectsChange(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.json")
	os.WriteFile(path, []byte(`{"v":1}`), 0644)

	var called int32
	w := NewFileWatcher(100 * time.Millisecond) // fast poll for testing
	w.Watch(path, func() {
		atomic.AddInt32(&called, 1)
	})
	w.Start()
	defer w.Stop()

	// Wait a bit for initial stat
	time.Sleep(200 * time.Millisecond)

	// Modify the file
	os.WriteFile(path, []byte(`{"v":2}`), 0644)

	// Wait for detection
	time.Sleep(300 * time.Millisecond)

	if atomic.LoadInt32(&called) == 0 {
		t.Fatal("handler should have been called after file change")
	}
}

func TestFileWatcher_NoFalsePositive(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "stable.json")
	os.WriteFile(path, []byte(`{"v":1}`), 0644)

	var called int32
	w := NewFileWatcher(100 * time.Millisecond)
	w.Watch(path, func() {
		atomic.AddInt32(&called, 1)
	})
	w.Start()
	defer w.Stop()

	// Wait several poll cycles without modifying the file
	time.Sleep(500 * time.Millisecond)

	if atomic.LoadInt32(&called) != 0 {
		t.Fatal("handler should not be called when file hasn't changed")
	}
}

func TestFileWatcher_MissingFile(t *testing.T) {
	var called int32
	w := NewFileWatcher(100 * time.Millisecond)
	w.Watch("/nonexistent/file.json", func() {
		atomic.AddInt32(&called, 1)
	})
	w.Start()
	defer w.Stop()

	// Should not panic or call handler
	time.Sleep(300 * time.Millisecond)

	if atomic.LoadInt32(&called) != 0 {
		t.Fatal("handler should not be called for missing file")
	}
}

func TestFileWatcher_MultipleFiles(t *testing.T) {
	dir := t.TempDir()
	path1 := filepath.Join(dir, "a.json")
	path2 := filepath.Join(dir, "b.json")
	os.WriteFile(path1, []byte(`{}`), 0644)
	os.WriteFile(path2, []byte(`{}`), 0644)

	var called1, called2 int32
	w := NewFileWatcher(100 * time.Millisecond)
	w.Watch(path1, func() { atomic.AddInt32(&called1, 1) })
	w.Watch(path2, func() { atomic.AddInt32(&called2, 1) })
	w.Start()
	defer w.Stop()

	time.Sleep(200 * time.Millisecond)

	// Only modify file 1
	os.WriteFile(path1, []byte(`{"changed":true}`), 0644)
	time.Sleep(300 * time.Millisecond)

	if atomic.LoadInt32(&called1) == 0 {
		t.Error("handler1 should be called")
	}
	if atomic.LoadInt32(&called2) != 0 {
		t.Error("handler2 should NOT be called (file not changed)")
	}
}

func TestNewFileWatcher_MinInterval(t *testing.T) {
	// Interval < 100ms should be clamped to 5s
	w := NewFileWatcher(10 * time.Millisecond)
	if w.interval != 5*time.Second {
		t.Fatalf("expected interval clamped to 5s, got %v", w.interval)
	}

	// 100ms+ should be accepted as-is
	w2 := NewFileWatcher(200 * time.Millisecond)
	if w2.interval != 200*time.Millisecond {
		t.Fatalf("expected 200ms, got %v", w2.interval)
	}
}
