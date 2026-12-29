package schema

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func fixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"version.json":                        `{"version":"test"}`,
		"dictionary.json":                     `{"attributes":{"name":{"type":"string_t"},"process":{"type":"process"},"parent_process":{"type":"process"},"activity_id":{"type":"integer_t"},"category_uid":{"type":"integer_t"},"class_uid":{"type":"integer_t"},"type_uid":{"type":"long_t"},"cloud_name":{"type":"string_t"},"extra":{"type":"object"}}}`,
		"objects/object.json":                 `{"name":"object","attributes":{}}`,
		"objects/process.json":                `{"name":"process","attributes":{"name":{},"parent_process":{},"extra":{}}}`,
		"categories.json":                     `{"attributes":{"system":{"uid":1}}}`,
		"events/base_event.json":              `{"name":"base_event","category":"other","attributes":{"activity_id":{"requirement":"required"},"category_uid":{"requirement":"required"},"class_uid":{"requirement":"required"},"type_uid":{"requirement":"required"}}}`,
		"events/system/system.json":           `{"name":"system","category":"system","extends":"base_event","attributes":{}}`,
		"events/system/process_activity.json": `{"uid":7,"name":"process_activity","extends":"system","attributes":{"$include":["profiles/cloud.json"],"process":{"requirement":"required"}}}`,
		"profiles/cloud.json":                 `{"name":"cloud","attributes":{"cloud_name":{"requirement":"required"}}}`,
	}
	for path, data := range files {
		target := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestGenerateMirrorsSourcePaths(t *testing.T) {
	root := fixture(t)
	files, err := Generate(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"events.go", "events/base_event.go", "events/system/process_activity.go", "events/system/system.go", "objects/object.go", "objects/process.go", "profiles/cloud.go", "version.go"}
	if got := keys(files); !reflect.DeepEqual(got, want) {
		t.Fatalf("paths = %v, want %v", got, want)
	}
	again, err := Generate(root)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(files, again) {
		t.Fatal("generation is not deterministic")
	}
	event := string(files["events/system/process_activity.go"])
	for _, fragment := range []string{"package system", `"github.com/govaguard/go-ocsf/objects"`, "type ProcessActivityEvent struct", `ActivityID int64`, `*objects.Process`, `json:"activity_id"`, `json:"cloud_name,omitempty"`, "func (ProcessActivityEvent) OCSFClass() (categoryUID, classUID int64) { return 1, 1007 }"} {
		// Formatting aligns field types; compare whitespace-normalized source.
		if !strings.Contains(strings.Join(strings.Fields(event), " "), fragment) {
			t.Errorf("event missing %q:\n%s", fragment, event)
		}
	}
	object := string(files["objects/process.go"])
	if strings.Contains(object, "go-ocsf/objects") {
		t.Fatal("objects package imports itself")
	}
	if !strings.Contains(object, "*Process") {
		t.Fatal("recursive object pointer not preserved")
	}
	if !strings.Contains(string(files["profiles/cloud.go"]), "package profiles") {
		t.Fatal("profile package missing")
	}
	if strings.Contains(string(files["events/system/system.go"]), "OCSFClass") || strings.Contains(string(files["events/base_event.go"]), "OCSFClass") {
		t.Fatal("abstract event classes must not implement Event")
	}
	registry := strings.Join(strings.Fields(string(files["events.go"])), " ")
	for _, fragment := range []string{"package ocsf", `"github.com/govaguard/go-ocsf/events/system"`, "case 1007: return new(system.ProcessActivityEvent), nil", "func Unmarshal(data []byte) (Event, error)", "func Marshal(event Event) ([]byte, error)"} {
		if !strings.Contains(registry, fragment) {
			t.Errorf("registry missing %q:\n%s", fragment, files["events.go"])
		}
	}
}

func TestGenerateRejectsUnknownParent(t *testing.T) {
	root := fixture(t)
	path := filepath.Join(root, "events/base_event.json")
	if err := os.WriteFile(path, []byte(`{"name":"base_event","extends":"missing"}`), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Generate(root); err == nil || !strings.Contains(err.Error(), "unknown parent") {
		t.Fatalf("error = %v", err)
	}
}

func TestGenerateRejectsUnsafeInclude(t *testing.T) {
	root := fixture(t)
	path := filepath.Join(root, "profiles/cloud.json")
	if err := os.WriteFile(path, []byte(`{"name":"cloud","attributes":{"$include":["../outside.json"]}}`), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Generate(root); err == nil || !strings.Contains(err.Error(), "unsafe include") {
		t.Fatalf("error = %v", err)
	}
}

func TestGenerateRejectsDuplicateClassUID(t *testing.T) {
	root := fixture(t)
	path := filepath.Join(root, "events/system/process_copy.json")
	if err := os.WriteFile(path, []byte(`{"uid":7,"name":"process_copy","extends":"system","attributes":{}}`), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Generate(root); err == nil || !strings.Contains(err.Error(), "class_uid 1007") {
		t.Fatalf("error = %v", err)
	}
}

func TestGenerateRejectsUnknownCategory(t *testing.T) {
	root := fixture(t)
	path := filepath.Join(root, "events/system/system.json")
	if err := os.WriteFile(path, []byte(`{"name":"system","category":"missing","extends":"base_event","attributes":{}}`), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Generate(root); err == nil || !strings.Contains(err.Error(), "unknown category") {
		t.Fatalf("error = %v", err)
	}
}
