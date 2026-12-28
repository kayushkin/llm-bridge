package msg

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestHarnessModelListFindsAModelAndItsEfforts(t *testing.T) {
	list := HarnessModelList{Harness: HarnessCodex, Models: []HarnessModel{
		{ID: "first", Efforts: []HarnessModelEffort{{Value: "low"}, {Value: "ultra"}}, SupportsPersistent: true},
		{ID: "second"},
	}}
	first, offered := list.Model("first")
	if !offered || !first.TakesEffort("ultra") || first.TakesEffort("max") {
		t.Fatalf("first = %+v, offered %v; want ultra taken and max refused", first, offered)
	}
	if first.TakesEffort(EffortPersistent) {
		t.Fatal("persistent is a mode of the model, not one of its effort levels")
	}
	if second, offered := list.Model("second"); !offered || second.TakesEffort("low") {
		t.Fatalf("second = %+v, offered %v; want it offered with no effort setting", second, offered)
	}
	if _, offered := list.Model("third"); offered {
		t.Fatal("a model the program does not offer was found")
	}
}

// Turning persistent mode off is a request; saying nothing about it is not.
func TestConfigSessionRequestTellsPersistentOffFromAbsent(t *testing.T) {
	off := false
	encoded, err := json.Marshal(ConfigSessionRequest{Persistent: &off})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(encoded), `"persistent":false`) {
		t.Fatalf("turning persistent off was dropped: %s", encoded)
	}
	if encoded, err = json.Marshal(ConfigSessionRequest{Model: "sonnet"}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "persistent") {
		t.Fatalf("a request that says nothing about persistent mentions it: %s", encoded)
	}
}

// Going back to standard speed is a request too, and it names no tier.
func TestAConfigRequestSaysStandardSpeedApartFromSayingNothing(t *testing.T) {
	standard := ""
	encoded, err := json.Marshal(ConfigSessionRequest{ServiceTier: &standard})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(encoded), `"service_tier":""`) {
		t.Fatalf("going back to standard speed was dropped: %s", encoded)
	}
	if encoded, err = json.Marshal(ConfigSessionRequest{}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "service_tier") {
		t.Fatalf("a request that says nothing about speed mentions it: %s", encoded)
	}
}

func TestAModelAnswersItsServiceTierById(t *testing.T) {
	model := HarnessModel{ServiceTiers: []HarnessModelServiceTier{{ID: "priority", Name: "Fast"}}}
	if tier, found := model.ServiceTier("priority"); !found || tier.Name != "Fast" {
		t.Fatalf("priority answered %+v, %t", tier, found)
	}
	if _, found := model.ServiceTier(""); found {
		t.Fatal("standard speed is not a service tier")
	}
}
