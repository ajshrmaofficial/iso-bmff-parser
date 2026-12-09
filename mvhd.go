package main

import (
	"encoding/binary"
	"fmt"
	"io"
)

type BoxMvhdPayload struct {
	FullBox
	MediaTimes
	MvhdTail
}

type MvhdTail struct {
	Rate uint32
	Volume uint16
	Reserved1 uint16 
	Reserved2 [2]uint32
	Matrix [9]uint32
	PreDefined [6]uint32
	NextTrackID uint32
}

func (m BoxMvhdPayload) String() string {
	return fmt.Sprintf(
		"mvhd:\n"+
			"  Created:       %s\n"+
			"  Modified:      %s\n"+
			"  Timescale:     %d\n"+
			"  Duration:      %d (%.2fs)\n"+
			"  Rate:          %.2f\n"+
			"  Volume:        %.2f\n"+
			"  Next Track ID: %d",
		formatMP4Time(m.CreationTime), formatMP4Time(m.ModificationTime), m.Timescale,
		m.Duration, float64(m.Duration)/float64(m.Timescale),
		float64(m.Rate)/65536, // 16.16 fixed point
		float64(m.Volume)/256, // 8.8 fixed point
		m.NextTrackID,
	)
}

func parseMvhd(sr *io.SectionReader) (*BoxMvhdPayload, error) {
	var m BoxMvhdPayload
	if err := binary.Read(sr, binary.BigEndian, &m.FullBox); err != nil {
		return nil, fmt.Errorf("mvhd header: %w", err)
	}
	var err error
	if m.MediaTimes, err = readMediaTimes(sr, m.Version()); err != nil {
		return nil, fmt.Errorf("mvhd times: %w", err)
	}
	if err := binary.Read(sr, binary.BigEndian, &m.MvhdTail); err != nil {
		return nil, fmt.Errorf("mdhd tail: %w", err)
	}
	return &m, nil
}