package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func printHelp() {
	name := filepath.Base(os.Args[0])

	fmt.Printf(`%[1]s - inspect the box structure of ISO BMFF files (MP4, MOV, M4A, ...)

USAGE
  %[1]s <file> [mode ...] [-tree]

ARGUMENTS
  <file>    Video file to parse. Shows the box tree if no mode is given.
            Must be the first argument.

MODES
  Each mode prints every matching box in the file (for example, one per track).
  Several modes can be combined.

  -ftyp     Print the File Type box (brands and minor version)
  -mvhd     Print the Movie Header box (timescale, duration, rate, volume)
  -tkhd     Print the Track Header box (track ID, duration, layer, volume, width, height)
  -mdhd     Print the Media Header box (creation time, duration, language, etc)
  -hdlr     Print the Handler box (handler type such as vide/soun, and name)
  -elst     Print the Edit List box (edit duration, media time and rate per entry)
  -vmhd     Print the Video Media Header box (graphics mode, op color)
  -smhd     Print the Sound Media Header box (balance)

OPTIONS
  -tree     Also show the box tree when a mode is given

EXAMPLES
  %[1]s video.mp4                       Show the box tree
  %[1]s video.mp4 -mvhd                 Print only the mvhd box
  %[1]s video.mp4 -mvhd -tree           Show the box tree and the mvhd box
  %[1]s video.mp4 -tkhd -mdhd -hdlr     Print the track, media and handler boxes

TREE COLUMNS
  SIZE      Total box size in bytes, including the header
  HEADER    Header size in bytes
  OFFSET    Position of the box from the start of the file
`, name)
}
