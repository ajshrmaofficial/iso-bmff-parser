package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"time"
)

type FullBox struct { VersionAndFlags uint32 }

func (f FullBox) Version() uint32 { return f.VersionAndFlags >> 24 }
func (f FullBox) Flags() uint32 { return f.VersionAndFlags & 0x00FFFFFF }

type MediaTimes struct {
	CreationTime     uint64
	ModificationTime uint64
	Timescale        uint32
	Duration         uint64
}

const mp4ToUnixOffset = 2082844800

func formatMP4Time(secs uint64) string {
	if secs == 0 {
		return "not set"
	}
	return time.Unix(int64(secs)-mp4ToUnixOffset, 0).UTC().Format("2006-01-02 15:04:05 MST")
}

func readMediaTimes(r io.Reader, version uint32) (MediaTimes, error) {
	var t MediaTimes
	switch version {
	case 0:
		var v struct { Creation, Modification, Timescale, Duration uint32 }
		err := binary.Read(r, binary.BigEndian, &v)
		return MediaTimes{uint64(v.Creation), uint64(v.Modification), v.Timescale, uint64(v.Duration)}, err
	case 1:
		err := binary.Read(r, binary.BigEndian, &t)
		return t, err
	}
	return t, fmt.Errorf("unsupported version %d", version)
}

func adapt[T any](parse func(*io.SectionReader) (T, error)) func (*io.SectionReader) (any, error) {
	return func(p *io.SectionReader) (any, error) { return parse(p) }
}