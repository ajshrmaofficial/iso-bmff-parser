package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
)

type BoxHdlrPayload struct {
	FullBox
	HdlrBody
	Name string
}

type HdlrBody struct {
	_           uint32
	HandlerType [4]byte
	_           [3]uint32
}

func (b BoxHdlrPayload) String() string {
	return fmt.Sprintf(
		"hdlr:\n"+
			"  Handler Type:  %s\n"+
			"  Name:          %s",
		b.HandlerType[:], b.Name,
	)
}

func parseHdlr(sr *io.SectionReader) (*BoxHdlrPayload, error) {
	var h BoxHdlrPayload
	if err := binary.Read(sr, binary.BigEndian, &h.FullBox); err != nil {
		return nil, fmt.Errorf("hdlr version: %w", err)
	}
	if err := binary.Read(sr, binary.BigEndian, &h.HdlrBody); err != nil {
		return nil, fmt.Errorf("hdlr tail: %w", err)
	}
	name, err := io.ReadAll(sr)
	if err != nil {
		return nil, fmt.Errorf("hdlr name: %w", err)
	}
	h.Name = string(bytes.TrimRight(name, "\x00"))
	return &h, nil
}
