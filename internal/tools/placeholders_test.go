package tools

import "testing"

func TestIsPlaceholderWriteContent(t *testing.T) {
	if !IsPlaceholderWriteContent("[omitted 48 chars, 1 lines — written via tool]") {
		t.Fatal("expected placeholder")
	}
	if IsPlaceholderWriteContent("<!DOCTYPE html><html></html>") {
		t.Fatal("real html should not match")
	}
}
