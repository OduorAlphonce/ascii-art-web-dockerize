package main

import (
	"bufio"
	"os"
	"path/filepath"
	"testing"

	"ascii-art-web/utils"
)

func TestSplitStrByNewLines(t *testing.T) {
	input := "Hello\nWorld"
	expected := []string{"Hello", "\n", "World"}

	result := utils.SplitStrByNewLines(input)

	if len(result) != len(expected) {
		t.Fatalf("expected %d elements, got %d", len(expected), len(result))
	}

	for i := range expected {
		if result[i] != expected[i] {
			t.Errorf("at index %d: expected %q, got %q", i, expected[i], result[i])
		}
	}
}

func TestGetBannerMapping(t *testing.T) {
	path := filepath.Join("banners", "standard"+".txt")
	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("failed to open standard.txt: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	bannerMap := utils.GetBannerMapping(scanner)

	if len(bannerMap['A']) != 8 {
		t.Errorf("expected 8 lines for 'A', got %d", len(bannerMap['A']))
	}

	if _, exists := bannerMap[' ']; !exists {
		t.Errorf("space character not found in banner map")
	}

	// Check that the slices tied to each rune is the map contains 8 items
	for key, val := range bannerMap {
		if len(val) != 8 {
			t.Errorf("Found %v for %v rune, expected 8", len(val), string(key))
		}
	}
}
