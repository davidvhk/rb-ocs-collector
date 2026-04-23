package main

import (
	"encoding/xml"
	"testing"
)

func TestWalk(t *testing.T) {
	xmlData := `
		<ROOT>
			<SUB1>
				<ITEM>value1</ITEM>
				<ITEM>value2</ITEM>
			</SUB1>
			<SUB2>
				<LEAF>value3</LEAF>
			</SUB2>
		</ROOT>
	`

	var root Node
	err := xml.Unmarshal([]byte(xmlData), &root)
	if err != nil {
		t.Fatalf("Failed to unmarshal XML: %v", err)
	}

	pathMap := make(map[string]bool)
	walk(root, "", pathMap)

	expectedPaths := []string{
		"ROOT",
		"ROOT.SUB1",
		"ROOT.SUB1.ITEM",
		"ROOT.SUB2",
		"ROOT.SUB2.LEAF",
	}

	for _, p := range expectedPaths {
		if !pathMap[p] {
			t.Errorf("Expected path %s not found", p)
		}
	}

	if len(pathMap) != len(expectedPaths) {
		t.Errorf("Expected %d paths, got %d", len(expectedPaths), len(pathMap))
	}
}
