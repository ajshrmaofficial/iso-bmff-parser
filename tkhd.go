package main

import (
	"encoding/binary"
	"fmt"
	"io"
)

type BoxTkhdPayload struct {
	FullBox
	TkhdTimes
	TkhdTail
}

type TkhdTimes struct {
	CreationTime     uint64
	ModificationTime uint64
	TrackID          uint32
	_                uint32
	Duration         uint64
}

type TkhdTail struct {
	_ [2]uint32
	Layer uint16
	AlternateGroup uint16
	Volume uint16
	_ uint16
	Matrix [9]uint32
	Width uint32
	Height uint32
}

func (m BoxTkhdPayload) String() string {
	return fmt.Sprintf(
		"tkhd:\n"+
			"  Created:       %s\n"+
			"  Modified:      %s\n"+
			"  TrackID:       %d\n"+
			"  Duration:      %d\n"+
			"  Layer:         %d\n"+
			"  Volume:        %.2f\n"+
			"  Width:         %.0f\n"+
			"  Height:        %.0f",
		formatMP4Time(m.CreationTime), formatMP4Time(m.ModificationTime),
		m.TrackID, m.Duration, 
		m.Layer,
		float64(m.Volume)/256, // 8.8 fixed point	
		float64(m.Width)/65536, float64(m.Height)/65536, // 16.16 fixed point

	)
}

func parseTkhd(sr *io.SectionReader) (*BoxTkhdPayload, error) {
	var t BoxTkhdPayload
	if err := binary.Read(sr, binary.BigEndian, &t.FullBox); err != nil {
		return nil, fmt.Errorf("tkhd version: %w", err)
	}
	version := t.Version()

	switch version {
	case 0:
		var timeInfo32Bit struct { CreationTime, ModificationTime, TrackID, _, Duration uint32 }
		if err := binary.Read(sr, binary.BigEndian, &timeInfo32Bit); err != nil {
			return nil, fmt.Errorf("tkhd timeInfo32bit: %w", err)
		}
		t.TkhdTimes = TkhdTimes{
			CreationTime: uint64(timeInfo32Bit.CreationTime), 
			ModificationTime: uint64(timeInfo32Bit.ModificationTime), 
			TrackID: timeInfo32Bit.TrackID, 
			Duration: uint64(timeInfo32Bit.Duration),
		}
	case 1:
		if err := binary.Read(sr, binary.BigEndian, &t.TkhdTimes); err != nil {
			return nil, fmt.Errorf("tkhd times 64bit: %w", err)
		}
	}

	if err := binary.Read(sr, binary.BigEndian, &t.TkhdTail); err != nil {
		return nil, fmt.Errorf("tkhd restTkhdBox: %w", err)
	}
	
	return &tkhdBox, nil
}