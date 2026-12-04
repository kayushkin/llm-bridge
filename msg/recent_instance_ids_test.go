package msg

import (
	"reflect"
	"testing"
)

func TestRecentInstanceIDsAfterPick(t *testing.T) {
	cases := []struct {
		name         string
		recent       []string
		previousLast string
		picked       string
		want         []string
	}{
		{"first pick ever", nil, "", "inst_a", []string{"inst_a"}},
		{"a record from before the list keeps its last instance second", nil, "inst_a", "inst_b", []string{"inst_b", "inst_a"}},
		{"picking the last instance again does not repeat it", nil, "inst_a", "inst_a", []string{"inst_a"}},
		{"a pick moves to the front", []string{"inst_a", "inst_b", "inst_c"}, "inst_a", "inst_c", []string{"inst_c", "inst_a", "inst_b"}},
		{"the list wins over the last instance once it exists", []string{"inst_a", "inst_b"}, "inst_z", "inst_c", []string{"inst_c", "inst_a", "inst_b"}},
		{"no pick changes nothing", []string{"inst_a"}, "inst_a", "", []string{"inst_a"}},
	}
	for _, c := range cases {
		got := RecentInstanceIDsAfterPick(c.recent, c.previousLast, c.picked)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestRecentInstanceIDsAfterPickKeepsAtMostTheMaximum(t *testing.T) {
	recent := []string{}
	for i := 0; i < MaximumRecentInstanceIDs+3; i++ {
		recent = RecentInstanceIDsAfterPick(recent, "", string(rune('a'+i)))
	}
	if len(recent) != MaximumRecentInstanceIDs {
		t.Fatalf("kept %d, want %d", len(recent), MaximumRecentInstanceIDs)
	}
	if recent[0] != string(rune('a'+MaximumRecentInstanceIDs+2)) {
		t.Fatalf("newest pick is not first: %v", recent)
	}
}
