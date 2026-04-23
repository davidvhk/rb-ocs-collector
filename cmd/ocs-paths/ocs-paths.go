package main

import (
	"encoding/xml"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
)

// Node represents an XML element for tree traversal
type Node struct {
	XMLName xml.Name
	Nodes   []Node `xml:",any"`
}

func main() {
	// 1. Define Command Line Flags
	helpPtr := flag.Bool("h", false, "Display help and usage")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "OCS Path Finder - Engineering Tool\n")
		fmt.Fprintf(os.Stderr, "Usage: ocs-paths [options] <file.ocs>\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if *helpPtr || flag.NArg() == 0 {
		flag.Usage()
		return
	}

	filePath := flag.Arg(0)

	// 2. Open the OCS File
	file, err := os.Open(filePath)
	if err != nil {
		fmt.Printf("Error: Could not open file %s: %v\n", filePath, err)
		os.Exit(1)
	}
	defer file.Close()

	// 3. Parse the XML
	var root Node
	decoder := xml.NewDecoder(file)
	if err := decoder.Decode(&root); err != nil {
		fmt.Printf("Error: Failed to parse XML: %v\n", err)
		os.Exit(1)
	}

	// 4. Walk the tree and collect paths
	pathMap := make(map[string]bool)
	walk(root, "", pathMap)

	// 5. Sort and Print
	var sortedPaths []string
	for p := range pathMap {
		sortedPaths = append(sortedPaths, p)
	}
	sort.Strings(sortedPaths)

	fmt.Printf("Analyzing: %s\n", filePath)
	fmt.Println(strings.Repeat("-", 40))
	for _, p := range sortedPaths {
		fmt.Println(p)
	}
}

func walk(n Node, prefix string, pathMap map[string]bool) {
	var currentPath string
	if prefix == "" {
		currentPath = n.XMLName.Local
	} else {
		currentPath = prefix + "." + n.XMLName.Local
	}

	pathMap[currentPath] = true

	for _, child := range n.Nodes {
		walk(child, currentPath, pathMap)
	}
}
