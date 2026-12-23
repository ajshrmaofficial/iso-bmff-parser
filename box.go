package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

type BoxType uint32

const (
	BoxFtyp BoxType = 'f'<<24 | 't'<<16 | 'y'<<8 | 'p'
	BoxMoov BoxType = 'm'<<24 | 'o'<<16 | 'o'<<8 | 'v'
	BoxMvhd BoxType = 'm'<<24 | 'v'<<16 | 'h'<<8 | 'd'
	BoxMdat BoxType = 'm'<<24 | 'd'<<16 | 'a'<<8 | 't'
	BoxTkhd BoxType = 't'<<24 | 'k'<<16 | 'h'<<8 | 'd'
	BoxMdhd BoxType = 'm'<<24 | 'd'<<16 | 'h'<<8 | 'd'
	BoxElst BoxType = 'e'<<24 | 'l'<<16 | 's'<<8 | 't'
	BoxHdlr BoxType = 'h'<<24 | 'd'<<16 | 'l'<<8 | 'r'
	BoxVmhd BoxType = 'v'<<24 | 'm'<<16 | 'h'<<8 | 'd'
	BoxSmhd BoxType = 's'<<24 | 'm'<<16 | 'h'<<8 | 'd'
)

var containers = map[string]int64{
	"moov": 0, "trak": 0, "mdia": 0, "minf": 0,
	"stbl": 0, "edts": 0, "dinf": 0, "udta": 0,
	"dref": 8,
}

func (t BoxType) String() string {
	return string([]byte{byte(t >> 24), byte(t >> 16), byte(t >> 8), byte(t)})
}

type Box struct {
	Size uint64
	Type [4]byte
	HeaderSize uint64
	Offset int64
	Children []Box
}

var parsers = map[BoxType]func(*io.SectionReader) (any, error) {
	BoxFtyp: adapt(parseFtyp),
	BoxMvhd: adapt(parseMvhd),
	BoxTkhd: adapt(parseTkhd),
	BoxMdhd: adapt(parseMdhd),
	BoxElst: adapt(parseElst),
	BoxHdlr: adapt(parseHdlr),
	BoxVmhd: adapt(parseVmhd),
	BoxSmhd: adapt(parseSmhd),
}

var ErrUnsupported = errors.New("unsupported box type")

func (b Box) End() int64 {
	return b.Offset + int64(b.Size)
}

func (b Box) PayloadOffset() int64 {
	return b.Offset + int64(b.HeaderSize)
}

func (b Box) Payload(r io.ReaderAt) *io.SectionReader {
	return io.NewSectionReader(r, b.PayloadOffset(), b.End()-b.PayloadOffset())
}

func (box *Box) boxInfo() {
	fmt.Printf("Type: %s, Size: %d, Header Size: %d, Offset: %d\n", box.Type, box.Size, box.HeaderSize, box.Offset)
}

// Returns Box Header
func readBoxHeader(r io.ReaderAt, offset, end int64) (Box, error) {
	sr := io.NewSectionReader(r, offset, end-offset)
	var raw struct {
		Size uint32
		Type [4]byte
	}
	if err := binary.Read(sr, binary.BigEndian, &raw); err != nil {
		return Box{}, fmt.Errorf("header at offset %d: %w", offset, err)
	}

	box := Box{Size: uint64(raw.Size), Type: raw.Type, HeaderSize: 8, Offset: offset}

	switch raw.Size {
	case 1:
		if err := binary.Read(sr, binary.BigEndian, &box.Size); err != nil {
			return Box{}, fmt.Errorf("large size at offset %d: %w", offset, err)
		}
		box.HeaderSize = 16
	case 0:
		box.Size = uint64(end - offset)
	}

	if box.Size < box.HeaderSize || box.Size > uint64(end-offset) {
		return Box{}, fmt.Errorf("bad size %d for box at offset %d", box.Size, offset)
	}

	return box, nil
}

func (b Box) ParsePayload(r io.ReaderAt) (any, error) {
	parse, ok := parsers[BoxType(binary.BigEndian.Uint32(b.Type[:]))]
	if !ok {
		return nil, ErrUnsupported
	}
	return parse(b.Payload(r))
}

// Traverses the file structure and returns Box array
func readBoxes(r io.ReaderAt, start, end int64) ([]Box, error) {
	var boxes []Box
	for offset := start; offset < end; {
		box, err := readBoxHeader(r, offset, end)
		if err != nil {
			return nil, err
		}
		if skip, ok := containers[string(box.Type[:])]; ok {
			box.Children, err = readBoxes(r, box.PayloadOffset() + skip, box.End())
			if err != nil {
				return nil, err
			}
		}
		boxes = append(boxes, box)
		offset = box.End()
	}
	return boxes, nil
}

func findBoxes(boxes []Box, t BoxType) []Box {
	var result []Box
	findBoxesInto(boxes, t, &result)
	return result
}

func findBoxesInto(boxes []Box, t BoxType, result *[]Box) {
	for _, b := range boxes {
		if BoxType(binary.BigEndian.Uint32(b.Type[:])) == t {
			*result = append(*result, b)
		}
		if len(b.Children) > 0 {
			findBoxesInto(b.Children, t, result)
		}
	}
}
