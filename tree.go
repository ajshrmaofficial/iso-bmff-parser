package main

import "fmt"

func printBoxTree(boxes []Box) {
	width := 4*treeDepth(boxes) + 4
	fmt.Printf("%-*s %10s %6s %10s\n", width, "BOX", "SIZE", "HEADER", "OFFSET")
	printBoxRows(boxes, "", width)
}

func treeDepth(boxes []Box) int {
	depth := 0
	for _, b := range boxes {
		depth = max(depth, 1+treeDepth(b.Children))
	}
	return depth
}

func printBoxRows(boxes []Box, prefix string, width int) {
	for i, box := range boxes {
		branch, indent := "├── ", "│   "
		if i == len(boxes)-1 {
			branch, indent = "└── ", "    "
		}
		label := prefix + branch + string(box.Type[:])
		fmt.Printf("%-*s %10d %6d %10d\n", width, label, box.Size, box.HeaderSize, box.Offset)
		printBoxRows(box.Children, prefix+indent, width)
	}
}
