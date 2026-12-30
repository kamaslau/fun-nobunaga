//go:build windows

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestQuotedValueAfterKey(t *testing.T) {
	content := `"0" { "path" "C:\\Steam" "label" "" }`
	got, ok := quotedValueAfterKey(content, "path")
	if !ok || got != `C:\Steam` {
		t.Fatalf("quotedValueAfterKey(path) = %q, %v, want %q, true", got, ok, `C:\Steam`)
	}

	content = `"installdir" "Nobunaga's Ambition Souzou"`
	got, ok = quotedValueAfterKey(content, "installdir")
	if !ok || got != `Nobunaga's Ambition Souzou` {
		t.Fatalf("quotedValueAfterKey(installdir) = %q, %v", got, ok)
	}

	if _, ok := quotedValueAfterKey(content, "missing"); ok {
		t.Fatal("quotedValueAfterKey(missing) unexpectedly ok")
	}
}

func TestUnescapeVDF(t *testing.T) {
	got := unescapeVDF(`C:\\Steam\Game`)
	want := `C:\Steam\Game`
	if got != want {
		t.Fatalf("unescapeVDF = %q, want %q", got, want)
	}
}

func TestFindGameExeInLibrary(t *testing.T) {
	root := t.TempDir()
	manifestDir := filepath.Join(root, "steamapps")
	if err := os.MkdirAll(manifestDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(manifestDir, "appmanifest_292990.acf"),
		[]byte(`"installdir" "Custom Game"`),
		0o644,
	); err != nil {
		t.Fatal(err)
	}

	exeDir := filepath.Join(root, "steamapps", "common", "Custom Game")
	if err := os.MkdirAll(exeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	exePath := filepath.Join(exeDir, "NOBU14PK.exe")
	if err := os.WriteFile(exePath, nil, 0o644); err != nil {
		t.Fatal(err)
	}

	got := findGameExeInLibrary(root)
	if got != exePath {
		t.Fatalf("findGameExeInLibrary = %q, want %q", got, exePath)
	}
}

func TestFindGameExeInLibraryFallback(t *testing.T) {
	root := t.TempDir()
	exeDir := filepath.Join(root, "steamapps", "common", "Nobunaga's Ambition Souzou")
	if err := os.MkdirAll(exeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	exePath := filepath.Join(exeDir, "NOBU14PK.exe")
	if err := os.WriteFile(exePath, nil, 0o644); err != nil {
		t.Fatal(err)
	}

	got := findGameExeInLibrary(root)
	if got != exePath {
		t.Fatalf("findGameExeInLibrary fallback = %q, want %q", got, exePath)
	}
}
