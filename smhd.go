package main

import (
	"encoding/binary"
	"fmt"
	"io"
)

type BoxSmhdPayload struct {
	FullBox
	SmhdTail
}

type SmhdTail struct {
	Balance int16
	_       uint16
}

func (b BoxSmhdPayload) String() string {
	return fmt.Sprintf(
		"smhd:\n"+
			"  Balance:   %d",
		b.Balance,
	)
}

func parseSmhd(sr *io.SectionReader) (*BoxSmhdPayload, error) {
	var s BoxSmhdPayload
	if err := binary.Read(sr, binary.BigEndian, &s.FullBox); err != nil {
		return nil, fmt.Errorf("smhd version: %w", err)
	}
	if err := binary.Read(sr, binary.BigEndian, &s.SmhdTail); err != nil {
		return nil, fmt.Errorf("smhd tail: %w", err)
	}

	return &s, nil
}