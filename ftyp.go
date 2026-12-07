package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"strings"
)

type BoxFtypPayload struct {
	MajorBrand [4]byte
	MinorVersion uint32
	CompatibleBrands [][4]byte
}

func (f BoxFtypPayload) String() string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "ftyp:\n  Major Brand:   %s\n  Minor Version: %d\n  Compatible:   ", f.MajorBrand[:], f.MinorVersion)
	for _, b := range f.CompatibleBrands {
		fmt.Fprintf(&sb, " %s", b[:])
	}
	return sb.String()
}

func parseFtyp(sr *io.SectionReader) (*BoxFtypPayload, error) {
	var raw struct {
		MajorBrand [4]byte
		MinorVersion uint32
	}
	if err := binary.Read(sr, binary.BigEndian, &raw); err != nil {
		return nil, fmt.Errorf("ftyp: %w", err)
	}
	brands := make([][4]byte, (sr.Size() - 8) / 4)
	if err := binary.Read(sr, binary.BigEndian, &brands); err != nil {
		return nil, fmt.Errorf("ftyp brands: %w", err)
	}
	return &BoxFtypPayload{raw.MajorBrand, raw.MinorVersion, brands}, nil
}