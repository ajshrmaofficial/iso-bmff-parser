package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"time"
)

type BoxMvhdPayload struct {
	VersionAndFlags uint32
	CreationTime uint64
	ModificationTime uint64
	Timescale uint32
	Duration uint64
	Rate uint32
	Volume uint16
	Reserved1 uint16 
	Reserved2 [2]uint32
	Matrix [9]uint32
	PreDefined [6]uint32
	NextTrackID uint32
}

const mp4ToUnixOffset = 2082844800

func formatMP4Time(secs uint64) string {
	if secs == 0 {
		return "not set"
	}
	return time.Unix(int64(secs)-mp4ToUnixOffset, 0).UTC().Format("2006-01-02 15:04:05 MST")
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

func (mvhdBox BoxMvhdPayload) Version() uint32 {
	return mvhdBox.VersionAndFlags >> 24
}

func (mvhdBox BoxMvhdPayload) Flags() uint32 {
	return mvhdBox.VersionAndFlags & 0x00FFFFFF
}

func parseMvhd(sr *io.SectionReader) (*BoxMvhdPayload, error) {
	var versionAndFlags uint32
	if err := binary.Read(sr, binary.BigEndian, &versionAndFlags); err != nil {
		return nil, fmt.Errorf("mvhd version: %w", err)
	}
	version := versionAndFlags >> 24
	// flags := versionAndFlags & 0x00FFFFFF

	mvhdBox := BoxMvhdPayload{VersionAndFlags: versionAndFlags}

	switch version {
	case 0:
		var timeInfo32Bit struct {
			CreationTime uint32
			ModificationTime uint32
			TimeScale uint32
			Duration uint32
		}
		if err := binary.Read(sr, binary.BigEndian, &timeInfo32Bit); err != nil {
			return nil, fmt.Errorf("mvhd timeInfo32bit: %w", err)
		}
		mvhdBox.CreationTime = uint64(timeInfo32Bit.CreationTime)
		mvhdBox.ModificationTime = uint64(timeInfo32Bit.ModificationTime)
		mvhdBox.Timescale = timeInfo32Bit.TimeScale
		mvhdBox.Duration = uint64(timeInfo32Bit.Duration)
	case 1:
		var timeInfo64Bit struct {
			CreationTime uint64
			ModificationTime uint64
			TimeScale uint32
			Duration uint64
		}
		if err := binary.Read(sr, binary.BigEndian, &timeInfo64Bit); err != nil {
			return nil, fmt.Errorf("mvhd timeInfo64Bit: %w", err)
		}
		mvhdBox.CreationTime = timeInfo64Bit.CreationTime
		mvhdBox.ModificationTime = timeInfo64Bit.ModificationTime
		mvhdBox.Timescale = timeInfo64Bit.TimeScale
		mvhdBox.Duration = timeInfo64Bit.Duration
	}

	var restMvhdBox struct {
		Rate uint32
		Volume uint16
		Reserved1 uint16
		Reserved2 [2]uint32
		Matrix [9]uint32
		Predefined [6]uint32
		NextTrackID uint32
	}
	if err := binary.Read(sr, binary.BigEndian, &restMvhdBox); err != nil {
		return nil, fmt.Errorf("mvhd restMvhdBox: %w", err)
	}
	mvhdBox.Rate = restMvhdBox.Rate
	mvhdBox.Volume = restMvhdBox.Volume
	mvhdBox.Reserved1 = restMvhdBox.Reserved1
	mvhdBox.Reserved2 = restMvhdBox.Reserved2
	mvhdBox.Matrix = restMvhdBox.Matrix
	mvhdBox.PreDefined = restMvhdBox.Predefined
	mvhdBox.NextTrackID = restMvhdBox.NextTrackID
	
	return &mvhdBox, nil
}