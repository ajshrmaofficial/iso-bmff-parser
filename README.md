# iso-bmff-parser

A small command-line tool, written in Go with no external dependencies, that
inspects the box structure of ISO Base Media File Format files (MP4, MOV, M4A, ...).
It prints the box tree and decodes the contents of selected boxes.

```
$ iso-bmff-parser video.mp4
BOX                                    SIZE HEADER     OFFSET
├── ftyp                                 32      8          0
├── free                                  8      8         32
├── mdat                            2840543      8         40
└── moov                               7625      8    2840583
    ├── mvhd                            108      8    2840591
    ├── trak                           3381      8    2840699
    │   ├── tkhd                         92      8    2840707
    │   ├── edts                         36      8    2840799
    │   │   └── elst                     28      8    2840807
    │   └── mdia                       3245      8    2840835
    │       ├── mdhd                     32      8    2840843
    │       ├── hdlr                     95      8    2840875
    │       └── minf                   3110      8    2840970
    │           ├── vmhd                 20      8    2840978
    │           ├── dinf                 36      8    2840998
    │           │   └── dref             28      8    2841006
    │           │       └── url          12      8    2841022
    ...
```

## Build and run

Requires Go (see `go.mod` for the version used).

```sh
go build -o bin/iso-bmff-parser .
./bin/iso-bmff-parser <file> [mode ...] [-tree]
```

Or run it directly:

```sh
go run . <file> [mode ...] [-tree]
```

Running with no arguments prints the help text.

## Usage

```
iso-bmff-parser <file> [mode ...] [-tree]
```

| Argument | Meaning |
|---|---|
| `<file>` | The file to parse. Must be the first argument. |
| `-ftyp` | Print the File Type box (brands, minor version) |
| `-mvhd` | Print the Movie Header box (times, timescale, duration, rate, volume) |
| `-tkhd` | Print the Track Header box (track ID, duration, layer, volume, width, height) |
| `-mdhd` | Print the Media Header box (times, timescale, duration, language) |
| `-hdlr` | Print the Handler box (handler type such as `vide`/`soun`, and name) |
| `-elst` | Print the Edit List box (edit duration, media time and rate per entry) |
| `-vmhd` | Print the Video Media Header box (graphics mode, op color) |
| `-smhd` | Print the Sound Media Header box (balance) |
| `-tree` | Show the box tree alongside a mode |

- With only a file, the tree is shown.
- With one or more modes, only those boxes are printed. Add `-tree` to also show the tree.
- A mode prints **every** matching box. A file with video and audio shows two `tkhd` boxes.
- Modes can be combined. Their output follows the order of the flags.

### Examples

```sh
iso-bmff-parser video.mp4                  # box tree
iso-bmff-parser video.mp4 -mvhd            # only the movie header
iso-bmff-parser video.mp4 -mvhd -tkhd      # several boxes at once
iso-bmff-parser video.mp4 -ftyp -tree      # tree plus the ftyp box
iso-bmff-parser video.mp4 -hdlr -vmhd      # handler and video header boxes
```

```
$ iso-bmff-parser video.mp4 -mvhd -ftyp
mvhd:
  Created:       not set
  Modified:      not set
  Timescale:     1000
  Duration:      5759 (5.76s)
  Rate:          1.00
  Volume:        1.00
  Next Track ID: 3
ftyp:
  Major Brand:   isom
  Minor Version: 512
  Compatible:    isom iso2 avc1 mp41
```

```
$ iso-bmff-parser video.mp4 -hdlr -vmhd
hdlr:
  Handler Type:  vide
  Name:          ISO Media file produced by Google Inc. Created on: 08/17/2020.
hdlr:
  Handler Type:  soun
  Name:          ISO Media file produced by Google Inc. Created on: 08/17/2020.
vmhd:
  Graphics Mode:  0
  OpColor:        [0 0 0]
```

### Tree columns

| Column | Meaning |
|---|---|
| `SIZE` | Total box size in bytes, including the header |
| `HEADER` | Header size in bytes (8, or 16 for 64-bit sizes) |
| `OFFSET` | Position of the box from the start of the file |

The `BOX` column widens to fit the deepest nesting, so the columns stay aligned.

## How it works

ISO BMFF files are a sequence of **boxes**. Each box has a header (a 32-bit size and a
4-character type, or a 64-bit size when the 32-bit one is `1`) followed by a payload.
Some boxes (`moov`, `trak`, `mdia`, ...) are containers whose payload is more boxes.
A few, like `dref`, have their own fields first and then child boxes, so the `containers`
map stores how many payload bytes to skip before the children start (0 for pure containers,
8 for `dref`: version and flags plus the entry count).

1. `readBoxes` walks the file and reads only box headers, recursing into containers.
   Payloads such as `mdat` are skipped, so the tree stays small even for very large files.
2. Positions are explicit: every function takes an `io.ReaderAt` plus offsets, so there is
   no shared file cursor to keep in sync.
3. Decoding a payload uses an `io.SectionReader` limited to that box, so a parser
   cannot read past the end of its own box.
4. A registry maps each box type to its parser, so supporting a new box doesn't touch the
   walking code.

### Project layout

| File | Contents |
|---|---|
| `main.go` | Argument handling and program flow |
| `box.go` | `Box`, `BoxType`, header and tree reading, `findBoxes`, `containers` and parser registry |
| `fullbox.go` | Shared pieces: `FullBox` (version and flags), `MediaTimes`, `formatMP4Time`, `adapt` |
| `tree.go` | Box tree printing |
| `help.go` | Help text |
| `ftyp.go`, `mvhd.go`, `tkhd.go`, `mdhd.go`, `hdlr.go`, `elst.go`, `vmhd.go`, `smhd.go` | One file per supported box: struct, parser and `String()` |

## Adding a new box

1. Create `<name>.go` with a payload struct, a `parseXxx(*io.SectionReader) (*Payload, error)`
   function and a `String()` method. Reuse `FullBox` (and `MediaTimes` where the layout matches).
2. Add the type constant in `box.go`, for example
   `BoxXxxx BoxType = 'x'<<24 | 'x'<<16 | 'x'<<8 | 'x'`.
3. Register it in the `parsers` map: `BoxXxxx: adapt(parseXxxx),`.
4. Add the flag to `modeArgMap` in `main.go` and a line to the help text in `help.go`.
5. If the new box contains other boxes, add its 4-character type to the `containers` map. The
   value is the number of payload bytes to skip before the children (0 for a pure container,
   8 for a box like `dref` with a version/flags word and an entry count first).

Field layouts and meanings come from ISO/IEC 14496-12. Some values are fixed-point
numbers (for example `rate` is 16.16, `volume` is 8.8) and times count seconds since
1904-01-01 UTC. The parsers convert both for display.

## Current limitations

- Only `ftyp`, `mvhd`, `tkhd`, `mdhd`, `hdlr`, `elst`, `vmhd` and `smhd` payloads are
  decoded. Every other box, including the sample tables (`stsd`, `stts`, `stsz`, ...),
  still appears in the tree.
- Mode flags must come after the file name.
- An unknown mode flag is reported as `No Box Found for <flag>`, the same message as a
  known box that the file doesn't contain.
- `meta` is not treated as a container, and `uuid` boxes are not handled specially.
- A time of `0` is shown as `not set` rather than as 1904-01-01.

## Sample files

`assets/` and `bin/` are listed in `.gitignore`, so no sample file is included. Use any
`.mp4`, `.mov` or `.m4a` file.
