package main

import (
	"encoding/binary"
	"fmt"
	"io"
)

type BoxMdhdPayload struct {
	FullBox
	MediaTimes
	MdhdTail
}

type MdhdTail struct {
	LanguageAndReserved uint16
	PreDefined uint16
}

func (mdhdBox BoxMdhdPayload) Language() string {
	raw := mdhdBox.LanguageAndReserved
	return string([]byte{
		byte((raw>>10)&0x1F) + 0x60,
		byte((raw>>5)&0x1F) + 0x60,
		byte(raw&0x1F) + 0x60,
	})
}

func (m BoxMdhdPayload) String() string {
	m.Language()
	return fmt.Sprintf(
		"mdhd:\n"+
			"  Created:       %s\n"+
			"  Modified:      %s\n"+
			"  Timescale:     %d\n"+
			"  Duration:      %d (%.2fs)\n" +
			"  Language:      %s\n",
		formatMP4Time(m.CreationTime), formatMP4Time(m.ModificationTime), m.Timescale,
		m.Duration, float64(m.Duration)/float64(m.Timescale),
		m.Language(),
	)
}

func parseMdhd(sr *io.SectionReader) (*BoxMdhdPayload, error) {
	var m BoxMdhdPayload
	if err := binary.Read(sr, binary.BigEndian, &m.FullBox); err != nil {
		return nil, fmt.Errorf("mdhd header: %w", err)
	}
	var err error
	if m.MediaTimes, err = readMediaTimes(sr, m.Version()); err != nil {
		return nil, fmt.Errorf("mdhd times: %w", err)
	}
	if err := binary.Read(sr, binary.BigEndian, &m.MdhdTail); err != nil {
		return nil, fmt.Errorf("mdhd language: %w", err)
	}
	return &m, nil
}