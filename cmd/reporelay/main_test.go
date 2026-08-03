package main

import (
	"reflect"
	"testing"
)

func TestParseProviderSelection(t *testing.T) {
	providers, err := parseProviderSelection("2, 1,2\n")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"codex", "qoder"}
	if !reflect.DeepEqual(providers, want) {
		t.Fatalf("got %v, want %v", providers, want)
	}
}

func TestParseProviderSelectionRejectsEmptyAndInvalid(t *testing.T) {
	for _, value := range []string{"", "0", "6", "codex", "1,x"} {
		if _, err := parseProviderSelection(value); err == nil {
			t.Fatalf("expected %q to fail", value)
		}
	}
}
