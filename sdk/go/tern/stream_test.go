package tern

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestSharedChunkedFrame(t *testing.T) {
	data, err := os.ReadFile("../../rust/tests/fixtures/frame.json")
	if err != nil {
		t.Fatal(err)
	}
	var expected string
	if err := json.Unmarshal(data, &expected); err != nil {
		t.Fatal(err)
	}
	body, err := Marshal(FrameMsg{SF: "s", S: 1, Ops: []Op{OpText("a", "append", "界\n<&")}})
	if err != nil {
		t.Fatal(err)
	}
	if got := Encode(VerbFrame, nil, body, 46, "1"); string(got) != expected {
		t.Fatalf("got %q, want %q", got, expected)
	}
}

func TestSharedInputStreams(t *testing.T) {
	data, err := os.ReadFile("../../rust/tests/fixtures/input.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Input    string
		Expected []any
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		input := []byte(c.Input)
		for split := range len(input) + 1 {
			var parser Parser
			var keys KeyDecoder
			var got []any
			add := func(batch []Key) {
				for _, key := range batch {
					got = append(got, key)
				}
			}
			items := append(parser.Feed(input[:split]), parser.Feed(input[split:])...)
			for _, item := range append(items, parser.Flush()...) {
				if item.Keys != nil {
					add(keys.Feed(item.Keys))
				} else if r, ok := item.Event.(*Range); ok {
					got = append(got, r)
				} else {
					t.Fatalf("unexpected input at byte %d: %+v", split, item)
				}
			}
			add(keys.Flush())
			encoded, err := json.Marshal(got)
			if err != nil {
				t.Fatal(err)
			}
			var decoded []any
			if err := json.Unmarshal(encoded, &decoded); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(decoded, c.Expected) {
				t.Fatalf("%q at byte %d: got %s, want %v", input, split, encoded, c.Expected)
			}
		}
	}
}
