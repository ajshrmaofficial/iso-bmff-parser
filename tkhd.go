package main

import (
	"encoding/binary"
	"fmt"
	"io"
)

type BoxTkhdPayload struct {
	VersionAndFlags uint32
	CreationTime uint64
	ModificationTime uint64
	TrackID uint32
	Reserved1 uint32
	Duration uint64
	Reserved2 [2]uint32
	Layer uint16
	AlternateGroup uint16
	Volume uint16
	Reserved3 uint16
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

func (tkhdBox BoxTkhdPayload) Version() uint32 {
	return tkhdBox.VersionAndFlags >> 24
}

func (tkhdBox BoxTkhdPayload) Flags() uint32 {
	return tkhdBox.VersionAndFlags & 0x00FFFFFF
}

func parseTkhd(sr *io.SectionReader) (*BoxTkhdPayload, error) {
	var versionAndFlags uint32
	if err := binary.Read(sr, binary.BigEndian, &versionAndFlags); err != nil {
		return nil, fmt.Errorf("tkhd version: %w", err)
	}
	version := versionAndFlags >> 24
	// flags := versionAndFlags & 0x00FFFFFF

	tkhdBox := BoxTkhdPayload{VersionAndFlags: versionAndFlags}

	switch version {
	case 0:
		var timeInfo32Bit struct {
			CreationTime uint32
			ModificationTime uint32
			TrackID uint32
			Reserved1 uint32
			Duration uint32
		}
		if err := binary.Read(sr, binary.BigEndian, &timeInfo32Bit); err != nil {
			return nil, fmt.Errorf("tkhd timeInfo32bit: %w", err)
		}
		tkhdBox.CreationTime = uint64(timeInfo32Bit.CreationTime)
		tkhdBox.ModificationTime = uint64(timeInfo32Bit.ModificationTime)
		tkhdBox.TrackID = timeInfo32Bit.TrackID
		tkhdBox.Reserved1 = timeInfo32Bit.Reserved1
		tkhdBox.Duration = uint64(timeInfo32Bit.Duration)
	case 1:
		var timeInfo64Bit struct {
			CreationTime uint64
			ModificationTime uint64
			TrackID uint32
			Reserved1 uint32
			Duration uint64
		}
		if err := binary.Read(sr, binary.BigEndian, &timeInfo64Bit); err != nil {
			return nil, fmt.Errorf("tkhd timeInfo64Bit: %w", err)
		}
		tkhdBox.CreationTime = timeInfo64Bit.CreationTime
		tkhdBox.ModificationTime = timeInfo64Bit.ModificationTime
		tkhdBox.TrackID = timeInfo64Bit.TrackID
		tkhdBox.Reserved1 = timeInfo64Bit.Reserved1
		tkhdBox.Duration = timeInfo64Bit.Duration
	}

	var restTkhdBox struct {
		Reserved2 [2]uint32
		Layer uint16
		AlternateGroup uint16
		Volume uint16
		Reserved3 uint16
		Matrix [9]uint32
		Width uint32
		Height uint32
	}
	if err := binary.Read(sr, binary.BigEndian, &restTkhdBox); err != nil {
		return nil, fmt.Errorf("tkhd restTkhdBox: %w", err)
	}
	tkhdBox.Reserved2 = restTkhdBox.Reserved2
	tkhdBox.Layer = restTkhdBox.Layer
	tkhdBox.AlternateGroup = restTkhdBox.AlternateGroup
	tkhdBox.Volume = restTkhdBox.Volume
	tkhdBox.Reserved3 = restTkhdBox.Reserved3
	tkhdBox.Matrix = restTkhdBox.Matrix
	tkhdBox.Width = restTkhdBox.Width
	tkhdBox.Height = restTkhdBox.Height
	
	return &tkhdBox, nil
}