package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestNumberRenderingPreservesPrecision(t *testing.T) {
	root, err := fromBytes([]byte(`{"large":9007199254740993,"timestamp":1605792858032,"decimal":0.1234567890123456789,"exponent":1.2300e+100}`))
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"large":     "9007199254740993",
		"timestamp": "1605792858032",
		"decimal":   "0.1234567890123456789",
		"exponent":  "1.2300e+100",
	} {
		node := root.find(treePosition{key})
		if node == nil {
			t.Fatalf("missing node %q", key)
		}
		if got := node.String(2, 0); got != want {
			t.Errorf("%s: got %q, want %q", key, got, want)
		}
	}
}

func TestFromReaderUsesProvidedReader(t *testing.T) {
	root, err := fromReader(strings.NewReader(`{"answer":42}`))
	if err != nil {
		t.Fatal(err)
	}
	node := root.find(treePosition{"answer"})
	if node == nil || node.String(0, 0) != "42" {
		t.Fatal("expected answer 42")
	}
}

func TestInvalidJSONReturnsError(t *testing.T) {
	for _, raw := range []string{"", "{", "true false", "null garbage", "01"} {
		if _, err := fromReader(strings.NewReader(raw)); err == nil {
			t.Errorf("expected an error for %q", raw)
		}
	}
}

func TestPreviewIsValidJSON(t *testing.T) {
	raw := `{"key\"with\tquotes":"100%\u0001\n","list":[true,null,{"unicode":"é"}]}`
	root, err := fromBytes([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	var want, got interface{}
	if err := json.Unmarshal([]byte(raw), &want); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(root.String(2, 0)), &got); err != nil {
		t.Fatalf("rendered invalid JSON: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("rendered JSON changed the values: got %#v, want %#v", got, want)
	}
}

func TestArrayIndexOutsideBounds(t *testing.T) {
	root, err := fromBytes([]byte("[1]"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"[-1]", "[1]", "[999]", "not-an-index"} {
		if got := root.find(treePosition{path}); got != nil {
			t.Errorf("out-of-bounds path %q returned a node", path)
		}
	}
}

func TestRootSelection(t *testing.T) {
	for _, raw := range []string{`{"a":1}`, "[1]", "9007199254740993", `"text"`, "true", "null"} {
		root, err := fromBytes([]byte(raw))
		if err != nil {
			t.Fatal(err)
		}
		if got := root.find(nil); got != root {
			t.Errorf("root selection for %q did not return the original node", raw)
		}
	}
}
