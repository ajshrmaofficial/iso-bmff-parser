package main

import (
	"encoding/binary"
	"fmt"
	"io"
)

type BoxVmhdPayload struct {
	FullBox
	VmhdTail
}

type VmhdTail struct {
	GraphicsMode uint16
	OpColor      [3]uint16
}

func (b BoxVmhdPayload) String() string {
	return fmt.Sprintf(
		"vmhd:\n"+
			"  Graphics Mode:  %d\n"+
			"  OpColor:        %v",
		b.GraphicsMode, b.OpColor,
	)
}

func parseVmhd(sr *io.SectionReader) (*BoxVmhdPayload, error) {
	var v BoxVmhdPayload
	if err := binary.Read(sr, binary.BigEndian, &v.FullBox); err != nil {
		return nil, fmt.Errorf("vmhd version: %w", err)
	}
	if err := binary.Read(sr, binary.BigEndian, &v.VmhdTail); err != nil {
		return nil, fmt.Errorf("vmhd body: %w", err)
	}

	return &v, nil
}
