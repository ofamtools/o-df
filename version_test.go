package main

import "testing"

func TestVersionDefaultNonEmpty(t *testing.T) {
	if devVersion() == "" || Version == "" {
		t.Fatal("version must not be empty")
	}
}
