package file

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func writeText(text string) WriteFunc {
	return func(w io.Writer) error {
		_, err := io.WriteString(w, text)
		return err
	}
}

func TestCreateReplaceAndCreateTemp(t *testing.T) {
	dir := t.TempDir()
	path := Path(dir, "icon", ".txt")
	if err := Create(path, 0o600, writeText("first")); err != nil {
		t.Fatal(err)
	}
	if err := Create(path, 0o600, writeText("duplicate")); err == nil {
		t.Fatal("Create replaced an existing file")
	}
	if err := Replace(path, 0o600, writeText("second")); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "second" {
		t.Fatalf("file contains %q", got)
	}

	temp, err := CreateTemp(dir, "icon-*", 0o600, writeText("temporary"))
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(temp) != dir {
		t.Fatalf("temporary path %q is outside %q", temp, dir)
	}
}

func TestWriteFailuresCleanUp(t *testing.T) {
	dir := t.TempDir()
	fail := func(io.Writer) error { return errors.New("intentional") }
	path := filepath.Join(dir, "failed")
	if err := Create(path, 0o600, fail); err == nil {
		t.Fatal("Create returned nil")
	}
	if _, err := CreateTemp(dir, "failed-*", 0o600, fail); err == nil {
		t.Fatal("CreateTemp returned nil")
	}
	replacePath := filepath.Join(dir, "replace-failed")
	if err := Replace(replacePath, 0o600, fail); err == nil {
		t.Fatal("Replace returned nil")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != filepath.Base(path) {
		t.Fatalf("CreateTemp left a temporary file: %v", entries)
	}
}

func TestWriteRejectsInvalidPaths(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "file")
	if err := os.WriteFile(file, []byte("content"), 0o600); err != nil {
		t.Fatal(err)
	}
	invalidDir := filepath.Join(file, "child")
	if err := Replace(filepath.Join(invalidDir, "target"), 0o600, writeText("content")); err == nil {
		t.Fatal("Replace returned nil for invalid directory")
	}
	if _, err := CreateTemp(invalidDir, "temp-*", 0o600, writeText("content")); err == nil {
		t.Fatal("CreateTemp returned nil for invalid directory")
	}

	targetDir := filepath.Join(root, "target-directory")
	if err := os.Mkdir(targetDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := Replace(targetDir, 0o600, writeText("content")); err == nil {
		t.Fatal("Replace replaced a directory")
	}
}

func TestPutCache(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "cache")
	first, err := PutCache(dir, ".png", 0o600, writeText("same content"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := PutCache(dir, ".png", 0o600, writeText("same content"))
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatalf("cache paths differ: %q != %q", first, second)
	}
	if filepath.Ext(first) != ".png" {
		t.Fatalf("cache extension = %q", filepath.Ext(first))
	}
	digest := sha256.Sum256([]byte("same content"))
	wantName := hex.EncodeToString(digest[:])[:32]
	if name := strings.TrimSuffix(filepath.Base(first), ".png"); name != wantName {
		t.Fatalf("cache name = %q, want %q", name, wantName)
	}
	if _, err := PutCache(dir, ".png", 0o600, func(io.Writer) error { return errors.New("intentional") }); err == nil {
		t.Fatal("PutCache returned nil for write failure")
	}
}

func TestPutCacheEntryReportsCreation(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "cache")
	first, err := PutCacheEntry(dir, ".png", 0o600, writeText("tracked content"))
	if err != nil {
		t.Fatal(err)
	}
	if !first.Created {
		t.Fatal("first cache write was not reported as created")
	}
	second, err := PutCacheEntry(dir, ".png", 0o600, writeText("tracked content"))
	if err != nil {
		t.Fatal(err)
	}
	if second.Created {
		t.Fatal("existing cache entry was reported as created")
	}
	if first.Path != second.Path {
		t.Fatalf("cache paths differ: %q != %q", first.Path, second.Path)
	}
}

func TestPutCacheEntryRejectsInvalidDirectory(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "not-a-directory")
	if err := os.WriteFile(file, []byte("content"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := PutCacheEntry(filepath.Join(file, "cache"), ".png", 0o600, writeText("content")); err == nil {
		t.Fatal("PutCacheEntry returned nil for invalid directory")
	}
}

func TestPutCacheEntryRejectsInvalidTargetPath(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "cache")
	extension := "." + strings.Repeat("x", 4096)
	if _, err := PutCacheEntry(dir, extension, 0o600, writeText("content")); err == nil {
		t.Fatal("PutCacheEntry returned nil for an overlong target path")
	}
}

func TestPutCacheEntryRejectsUnsafeExtension(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "cache")
	for _, extension := range []string{
		"png",
		".",
		"..",
		"../evil",
		".png/../../evil",
		`.png\..\..\evil`,
		".png:stream",
	} {
		if _, err := PutCacheEntry(dir, extension, 0o600, writeText("content")); err == nil {
			t.Fatalf("PutCacheEntry accepted extension %q", extension)
		}
	}
}

func TestPutCacheEntryTargetStaysInDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "cache")
	for _, extension := range []string{"", ".png", ".tar.gz"} {
		entry, err := PutCacheEntry(dir, extension, 0o600, writeText("content "+extension))
		if err != nil {
			t.Fatalf("PutCacheEntry(%q): %v", extension, err)
		}
		if filepath.Dir(entry.Path) != dir {
			t.Fatalf("PutCacheEntry(%q) wrote %q outside %q", extension, entry.Path, dir)
		}
	}
}

func TestMoveNewRejectsMissingSource(t *testing.T) {
	dir := t.TempDir()
	if err := moveNew(filepath.Join(dir, "missing"), filepath.Join(dir, "target"), 0o600); err == nil {
		t.Fatal("moveNew returned nil for missing source")
	}
}

func TestMoveNewDoesNotReplaceExistingTarget(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source")
	target := filepath.Join(dir, "target")
	if err := os.WriteFile(source, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("existing"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := moveNew(source, target, 0o600); err == nil {
		t.Fatal("moveNew replaced an existing target")
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "existing" {
		t.Fatalf("target contains %q", got)
	}
	if _, err := os.Stat(source); err != nil {
		t.Fatalf("source was removed: %v", err)
	}
}

func TestMoveNewCopyFallback(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source")
	target := filepath.Join(dir, "target")
	if err := os.WriteFile(source, []byte("fallback content"), 0o600); err != nil {
		t.Fatal(err)
	}
	linkUnavailable := func(string, string) error {
		return errors.New("hard links unavailable")
	}
	if err := moveNewWithLink(source, target, 0o600, linkUnavailable); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "fallback content" {
		t.Fatalf("target contains %q", got)
	}
	if _, err := os.Stat(source); !os.IsNotExist(err) {
		t.Fatalf("source still exists: %v", err)
	}
}

func TestPutCacheEntryConcurrentCreation(t *testing.T) {
	const writers = 8
	dir := filepath.Join(t.TempDir(), "cache")
	results := make(chan CacheEntry, writers)
	errors := make(chan error, writers)

	var wg sync.WaitGroup
	for range writers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			entry, err := PutCacheEntry(dir, ".png", 0o600, writeText("shared content"))
			if err != nil {
				errors <- err
				return
			}
			results <- entry
		}()
	}
	wg.Wait()
	close(results)
	close(errors)

	for err := range errors {
		t.Fatal(err)
	}
	created := 0
	path := ""
	for entry := range results {
		if entry.Created {
			created++
		}
		if path == "" {
			path = entry.Path
		} else if entry.Path != path {
			t.Fatalf("cache paths differ: %q != %q", entry.Path, path)
		}
	}
	if created != 1 {
		t.Fatalf("created entries = %d, want 1", created)
	}
}
