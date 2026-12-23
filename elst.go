package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"strings"
)

type BoxElstPayload struct {
	FullBox
	EntryCount uint32
	Entries    []Entry
}

type ElstEntryTimes struct {
	EditDuration      uint64
	MediaTime         int64
}

type Entry struct {
	ElstEntryTimes
	MediaRateInteger  int16
	MediaRateFraction int16
}

func (m BoxElstPayload) String() string {
	var sb strings.Builder
	fmt.Fprintf(&sb,
		"elst:\n"+
			"  Entry Count:     %d\n", m.EntryCount)

	for idx, entry := range m.Entries {
		fmt.Fprintf(&sb,
			"  Entry:           %d\n"+
			"    Edit Duration: %d\n"+
			"    Media Time:    %d\n"+
			"    Media Rate:    %d.%d\n",
			idx, entry.EditDuration, entry.MediaTime,
			entry.MediaRateInteger, entry.MediaRateFraction,
		)
	}
	return sb.String()
}

func parseElst(sr *io.SectionReader) (*BoxElstPayload, error) {
	var e BoxElstPayload
	if err := binary.Read(sr, binary.BigEndian, &e.FullBox); err != nil {
		return nil, fmt.Errorf("elst version: %w", err)
	}
	version := e.Version()

	if err := binary.Read(sr, binary.BigEndian, &e.EntryCount); err != nil {
		return nil, fmt.Errorf("elst entrycount: %w", err)
	}
	entryCount := e.EntryCount

	for idx := 0; idx < int(entryCount); idx++ {
		var entry Entry
		switch version {
		case 0:
			var timeInfo32Bit struct { EditDuration, MediaTime uint32 }
			if err := binary.Read(sr, binary.BigEndian, &timeInfo32Bit); err != nil {
				return nil, fmt.Errorf("elst timeInfo32Bit: %w", err)
			}
			entry.ElstEntryTimes = ElstEntryTimes{ EditDuration: uint64(timeInfo32Bit.EditDuration), MediaTime: int64(timeInfo32Bit.MediaTime) }
		case 1:
			if err := binary.Read(sr, binary.BigEndian, &entry.ElstEntryTimes); err != nil {
				return nil, fmt.Errorf("elst timeInfo64bit: %w", err)
			}
		}

		if err := binary.Read(sr, binary.BigEndian, &entry.MediaRateInteger); err != nil {
			return nil, fmt.Errorf("elst media rate integer: %w", err)
		}
		if err := binary.Read(sr, binary.BigEndian, &entry.MediaRateFraction); err != nil {
			return nil, fmt.Errorf("elst media rete fraction: %w", err)
		}

		e.Entries = append(e.Entries, entry)
	}

	return &e, nil
}
