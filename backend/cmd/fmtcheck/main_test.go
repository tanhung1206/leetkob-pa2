package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckFormatting_FailsOnUnformattedFile(t *testing.T) {
	dir := t.TempDir()
	badFile := filepath.Join(dir, "bad.go")
	if err := os.WriteFile(badFile, []byte("package sample\nfunc   bad( ) { }\n"), 0o600); err != nil {
		t.Fatalf("write temp file: %v", err)
	}

	var buf bytes.Buffer
	err := checkFormatting(dir, &buf)
	if err == nil {
		t.Fatalf("expected checkFormatting to fail on unformatted Go file, got nil")
	}
	if !strings.Contains(buf.String(), "bad.go") {
		t.Fatalf("expected output to mention bad.go, got %q", buf.String())
	}
}

func TestCheckFormatting_PassesOnFormattedFile(t *testing.T) {
	dir := t.TempDir()
	goodFile := filepath.Join(dir, "good.go")
	if err := os.WriteFile(goodFile, []byte("package sample\n\nfunc good() {}\n"), 0o600); err != nil {
		t.Fatalf("write temp file: %v", err)
	}

	var buf bytes.Buffer
	if err := checkFormatting(dir, &buf); err != nil {
		t.Fatalf("expected checkFormatting to pass, got %v", err)
	}
}
