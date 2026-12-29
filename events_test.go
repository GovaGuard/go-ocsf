package ocsf_test

import (
	"encoding/json"
	"strings"
	"testing"

	ocsf "github.com/govaguard/go-ocsf"
	"github.com/govaguard/go-ocsf/events/application"
	"github.com/govaguard/go-ocsf/events/system"
)

func TestMarshalFillsClassIdentifiers(t *testing.T) {
	event := application.APIActivityEvent{ActivityID: 2, Time: 1700000000000}
	data, err := ocsf.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	for field, want := range map[string]float64{"category_uid": 6, "class_uid": 6003, "type_uid": 600302, "activity_id": 2} {
		if got[field] != want {
			t.Errorf("%s = %v, want %v", field, got[field], want)
		}
	}
	if event.ClassUID != 0 || event.TypeUID != 0 {
		t.Fatal("Marshal modified its argument")
	}
	if _, err := ocsf.Marshal(&event); err != nil {
		t.Fatalf("pointer event: %v", err)
	}
}

func TestMarshalRejectsMismatchedIdentifiers(t *testing.T) {
	for name, event := range map[string]ocsf.Event{
		"class": &system.ProcessActivityEvent{ClassUID: 6003},
		"type":  system.ProcessActivityEvent{ActivityID: 1, TypeUID: 100702},
	} {
		if _, err := ocsf.Marshal(event); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
	if _, err := ocsf.Marshal((*system.ProcessActivityEvent)(nil)); err == nil {
		t.Error("nil pointer: expected error")
	}
	if _, err := ocsf.Marshal(nil); err == nil {
		t.Error("nil interface: expected error")
	}
}

func TestUnmarshalSelectsClass(t *testing.T) {
	data, err := ocsf.Marshal(system.ProcessActivityEvent{ActivityID: 1, Message: ptr("started")})
	if err != nil {
		t.Fatal(err)
	}
	event, err := ocsf.Unmarshal(data)
	if err != nil {
		t.Fatal(err)
	}
	process, ok := event.(*system.ProcessActivityEvent)
	if !ok {
		t.Fatalf("type = %T", event)
	}
	if process.ClassUID != 1007 || process.TypeUID != 100701 || process.Message == nil || *process.Message != "started" {
		t.Fatalf("decoded %+v", process)
	}
}

func TestUnmarshalErrors(t *testing.T) {
	for input, want := range map[string]string{
		`{"activity_id":1}`:             "missing class_uid",
		`{"class_uid":42}`:              "unknown class_uid 42",
		`{"class_uid":1007,"time":"x"}`: "class_uid 1007",
		`not json`:                      "ocsf:",
	} {
		if _, err := ocsf.Unmarshal([]byte(input)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error = %v, want %q", input, err, want)
		}
	}
}

func TestNewCoversEveryClass(t *testing.T) {
	count := 0
	for uid := int64(0); uid < 10000; uid++ {
		event, err := ocsf.New(uid)
		if err != nil {
			continue
		}
		count++
		if _, classUID := event.OCSFClass(); classUID != uid {
			t.Errorf("New(%d) returned class %d", uid, classUID)
		}
	}
	if count == 0 {
		t.Fatal("no event classes registered")
	}
}

func ptr[T any](v T) *T { return &v }
