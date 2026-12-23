package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"slices"
)

/*
 * Argument Structure
 * No Args - Show help
 * 1 - Video File to parse - shows file tree (default)
 * 2 - Mode - which box payload to print - <-ftyp/-mvhd/...> (doesn't shows file tree) // TODO - Have to add more box types
 * 3 - Include File Tree - Whether to show file tree or not - < -tree > - Optional when mode is not passed
 */

var modeArgMap = map[string]BoxType{
	"-ftyp": BoxFtyp,
	"-mvhd": BoxMvhd,
	"-tkhd": BoxTkhd,
	"-mdhd": BoxMdhd,
}

func main() {
	args := os.Args
	if len(args) == 1 {
		printHelp()
		return
	}

	filename := args[1]

	var flags []string
	showTree := slices.Contains(args[:], "-tree") || len(args) == 2
	if len(args) > 2 {
		flags = slices.DeleteFunc(args[2:], func(flag string) bool {
			return flag == "-tree"
		})
	}
	
	file, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	fi, err := file.Stat()
	if err != nil {
		log.Fatal(err)
	}
	fileSize := fi.Size()

	boxList, err := readBoxes(file, 0, fileSize)
	if err != nil {
		log.Fatal("Error while reading boxes", err)
	}

	if len(boxList) == 0 {
		log.Fatal("No Boxes found!")
	}

	if showTree {
		fmt.Printf("%-30s %10s %6s %10s\n", "BOX", "SIZE", "HEADER", "OFFSET")
		printBoxTree(boxList, "")
	}

	if len(flags) == 0 {
		return
	}

	for _, boxType := range flags {
		found := findBoxes(boxList, modeArgMap[boxType])
		if len(found) == 0 {
			log.Fatalf("No Box Found for %s", boxType)
		}
		for _, box := range found {
			boxPayload, err := box.ParsePayload(file)
			switch {
				case errors.Is(err, ErrUnsupported):
				case err != nil: log.Fatal(err)
				default: fmt.Println(boxPayload)
			}
		}
	}
}