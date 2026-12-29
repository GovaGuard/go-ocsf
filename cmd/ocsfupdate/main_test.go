package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLatestRelease(t *testing.T) {
	a, b, c := strings.Repeat("a", 40), strings.Repeat("b", 40), strings.Repeat("c", 40)
	remote := a + "\trefs/tags/1.9.0\n" + a + "\trefs/tags/v1.10.0\n" + b + "\trefs/tags/v1.10.0^{}\n" + c + "\trefs/tags/2.0.0-rc.1\n" + c + "\trefs/tags/1.8.9\n"
	got, err := latestRelease(remote)
	if err != nil {
		t.Fatal(err)
	}
	if got != (release{Version: "1.10.0", Tag: "v1.10.0", Commit: b}) {
		t.Fatalf("got %+v", got)
	}
	// A peeled commit must win regardless of ordering in ls-remote output.
	got, err = latestRelease(b + " refs/tags/1.10.0^{}\n" + a + " refs/tags/1.10.0\n")
	if err != nil || got.Commit != b {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestLatestReleaseRejectsInvalidTags(t *testing.T) {
	for _, tag := range []string{"1.2.3-rc1", "1.2", "01.2.3", "1.2.18446744073709551616"} {
		if _, err := latestRelease(strings.Repeat("a", 40) + " refs/tags/" + tag); err == nil {
			t.Errorf("accepted %s", tag)
		}
	}
}

func TestNewer(t *testing.T) {
	for _, tt := range []struct {
		a, b string
		want bool
	}{
		{"1.10.0", "1.9.0", true}, {"2.0.0", "1.99.99", true}, {"1.9.1", "1.9.0", true}, {"1.9.0", "1.9.0", false}, {"1.8.0", "1.9.0", false},
	} {
		if got := newer(tt.a, tt.b); got != tt.want {
			t.Errorf("newer(%s,%s) = %t", tt.a, tt.b, got)
		}
	}
}

func TestUpdateReadme(t *testing.T) {
	original := []byte("intro\n" + badgeStart + "\nold\n" + badgeEnd + "\nusage\n")
	r := release{Version: "1.10.0", Tag: "v1.10.0"}
	got, err := updateReadme(original, r)
	if err != nil {
		t.Fatal(err)
	}
	want := "intro\n" + versionBlock(r) + "\nusage\n"
	if string(got) != want {
		t.Fatalf("got %s", got)
	}
	if _, err := updateReadme([]byte("no markers"), r); err == nil {
		t.Fatal("accepted missing markers")
	}
}

func TestWriteUpdate(t *testing.T) {
	root := t.TempDir()
	write := func(path, data string) {
		t.Helper()
		target := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("objects/obsolete.go", generatedPrefix+"old; DO NOT EDIT.\n")
	write("objects/manual_test.go", "package objects\n")
	files := map[string][]byte{"objects/new.go": []byte(generatedPrefix + "new; DO NOT EDIT.\npackage objects\n")}
	if err := writeUpdate(root, files); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "objects/obsolete.go")); !os.IsNotExist(err) {
		t.Fatalf("stale file not removed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "objects/manual_test.go")); err != nil {
		t.Fatal(err)
	}
	if err := writeUpdate(root, map[string][]byte{"objects/manual_test.go": []byte("overwrite")}); err == nil {
		t.Fatal("overwrote handwritten file")
	}
}
