package cfb

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
)

const (
	noStream = 0xffffffff
	endChain = 0xfffffffe
)

type Reader struct {
	data       []byte
	sectorSize int
	fat        []uint32
	entries    []entry
}

type entry struct {
	name  string
	typ   byte
	start uint32
	size  uint64
}

func Open(data []byte) (*Reader, error) {
	if len(data) < 512 || !bytes.Equal(data[:8], []byte{0xd0, 0xcf, 0x11, 0xe0, 0xa1, 0xb1, 0x1a, 0xe1}) {
		return nil, errors.New("not an OLE/CFB document")
	}
	sectorSize := 1 << binary.LittleEndian.Uint16(data[30:32])
	r := &Reader{data: data, sectorSize: sectorSize}
	fatSectors := make([]uint32, 0, 109)
	for i := 0; i < 109; i++ {
		n := u32(data, 76+i*4)
		if n != noStream {
			fatSectors = append(fatSectors, n)
		}
	}
	if len(fatSectors) == 0 {
		return nil, errors.New("CFB contains no FAT")
	}
	for _, n := range fatSectors {
		s, err := r.sector(n)
		if err != nil {
			return nil, err
		}
		for i := 0; i+4 <= len(s); i += 4 {
			r.fat = append(r.fat, u32(s, i))
		}
	}
	dir, err := r.readChain(u32(data, 48), uint64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("read directory: %w", err)
	}
	for off := 0; off+128 <= len(dir); off += 128 {
		n := int(binary.LittleEndian.Uint16(dir[off+64 : off+66]))
		if dir[off+66] == 0 || n < 2 || n > 64 {
			continue
		}
		name := string(utf16le(dir[off : off+n-2]))
		r.entries = append(r.entries, entry{
			name:  name,
			typ:   dir[off+66],
			start: u32(dir, off+116),
			size:  binary.LittleEndian.Uint64(dir[off+120 : off+128]),
		})
	}
	if len(r.entries) == 0 {
		return nil, errors.New("CFB directory is empty")
	}
	return r, nil
}

func OpenFile(path string) (*Reader, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Open(data)
}

func (r *Reader) Stream(name string) ([]byte, error) {
	for _, e := range r.entries {
		if e.typ == 2 && e.name == name {
			return r.readChain(e.start, e.size)
		}
	}
	return nil, fmt.Errorf("CFB stream %q not found", name)
}

func (r *Reader) sector(n uint32) ([]byte, error) {
	off := (int(n) + 1) * r.sectorSize
	if off < 0 || off+r.sectorSize > len(r.data) {
		return nil, fmt.Errorf("sector %d is out of range", n)
	}
	return r.data[off : off+r.sectorSize], nil
}

func (r *Reader) readChain(start uint32, size uint64) ([]byte, error) {
	out := make([]byte, 0)
	seen := map[uint32]bool{}
	for start != noStream && start != endChain {
		if int(start) >= len(r.fat) || seen[start] {
			return nil, errors.New("invalid or cyclic CFB chain")
		}
		seen[start] = true
		s, err := r.sector(start)
		if err != nil {
			return nil, err
		}
		out = append(out, s...)
		start = r.fat[start]
	}
	if uint64(len(out)) > size {
		out = out[:size]
	}
	return out, nil
}

func u32(b []byte, off int) uint32 { return binary.LittleEndian.Uint32(b[off : off+4]) }

func utf16le(b []byte) []rune {
	r := make([]rune, 0, len(b)/2)
	for i := 0; i+1 < len(b); i += 2 {
		r = append(r, rune(binary.LittleEndian.Uint16(b[i:i+2])))
	}
	return r
}
