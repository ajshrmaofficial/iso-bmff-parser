package main

import "fmt"

func printBoxTree(boxes []Box, prefix string) {
	for i, box := range boxes {
		branch, indent := "├── ", "│   "
		if i == len(boxes)-1 { // last sibling closes the branch
			branch, indent = "└── ", "    "
		}
		label := prefix + branch + string(box.Type[:])
		fmt.Printf("%-30s %10d %6d %10d\n", label, box.Size, box.HeaderSize, box.Offset)
		printBoxTree(box.Children, prefix+indent)
	}
}
