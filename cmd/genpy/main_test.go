package main

import "testing"

func TestPythonFieldDeclaration(t *testing.T) {
	cases := []struct {
		name     string
		wireName string
		pyType   string
		optional bool
		comment  string
		want     string
	}{
		{"plain required", "title", "str", false, "", "title: str"},
		{"plain optional", "title", "str", true, "  # shown", "title: str | None = None  # shown"},
		{"keyword required", "from", "str", false, "", `from_: str = field(metadata={"json": "from"})`},
		{"keyword optional", "in", "list[str]", true, "", `in_: list[str] | None = field(default=None, metadata={"json": "in"})`},
		{"soft keyword stays", "type", "str", false, "", "type: str"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			got := pythonFieldDeclaration(testCase.wireName, testCase.pyType, testCase.optional, testCase.comment)
			if got != testCase.want {
				t.Errorf("pythonFieldDeclaration(%q, %q, %v, %q)\n got: %s\nwant: %s",
					testCase.wireName, testCase.pyType, testCase.optional, testCase.comment, got, testCase.want)
			}
		})
	}
}
