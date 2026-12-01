package container

import (
	"encoding/binary"
	"encoding/hex"
	"strings"
	"testing"
)

// Fixed 2x2 fixtures shared with the mux package tests. They are frozen
// encoder output: a lossy simple file, a lossless simple file, an extended
// still file (ICCP + VP8 + EXIF + XMP) and a two-frame animation.
const (
	fixtureLossy2x2 = `
		52 49 46 46 4C 00 00 00 57 45 42 50 56 50 38 20
		3F 00 00 00 B0 01 00 9D 01 2A 02 00 02 00 02 00
		34 25 B0 02 74 00 C9 A1 77 00 00 FE F1 BB 95 DE
		4B 70 39 9F 44 B5 CC 5A D8 53 9D D1 B5 B2 4B EA
		52 6B 5F 71 4F A9 2C 7E 50 49 A3 23 0D 19 DB 2D
		11 B0 00 00`

	fixtureLossless2x2 = `
		52 49 46 46 34 00 00 00 57 45 42 50 56 50 38 4C
		27 00 00 00 2F 01 40 00 10 1F 20 10 20 AC 39 77
		66 43 20 90 64 FE E8 02 11 A4 4D F6 A7 DA E4 F9
		0F 7C 70 55 1C 1F 48 88 E8 7F 08 00`

	fixtureExtendedLossy2x2 = `
		52 49 46 46 82 00 00 00 57 45 42 50 56 50 38 58
		0A 00 00 00 2C 00 00 00 01 00 00 01 00 00 49 43
		43 50 04 00 00 00 69 63 63 21 56 50 38 20 3F 00
		00 00 B0 01 00 9D 01 2A 02 00 02 00 02 00 34 25
		B0 02 74 00 C9 A1 77 00 00 FE F1 BB 95 DE 4B 70
		39 9F 44 B5 CC 5A D8 53 9D D1 B5 B2 4B EA 52 6B
		5F 71 4F A9 2C 7E 50 49 A3 23 0D 19 DB 2D 11 B0
		00 00 45 58 49 46 04 00 00 00 65 78 69 66 58 4D
		50 20 04 00 00 00 78 6D 70 21`

	fixtureExtendedLossless2x2 = `
		52 49 46 46 6A 00 00 00 57 45 42 50 56 50 38 58
		0A 00 00 00 3C 00 00 00 01 00 00 01 00 00 49 43
		43 50 04 00 00 00 69 63 63 21 56 50 38 4C 27 00
		00 00 2F 01 40 00 10 1F 20 10 20 AC 39 77 66 43
		20 90 64 FE E8 02 11 A4 4D F6 A7 DA E4 F9 0F 7C
		70 55 1C 1F 48 88 E8 7F 08 00 45 58 49 46 04 00
		00 00 65 78 69 66 58 4D 50 20 04 00 00 00 78 6D
		70 21`

	fixtureAnim2x2 = `
		52 49 46 46 BE 00 00 00 57 45 42 50 56 50 38 58
		0A 00 00 00 02 00 00 00 01 00 00 01 00 00 41 4E
		49 4D 06 00 00 00 00 00 00 00 00 00 41 4E 4D 46
		46 00 00 00 00 00 00 00 00 00 01 00 00 01 00 00
		64 00 00 02 56 50 38 20 2E 00 00 00 B0 01 00 9D
		01 2A 02 00 02 00 10 00 26 00 09 D2 E8 07 E0 00
		0E C0 00 FE F2 EB 7F FC C1 2B F2 0D DA 87 FF A1
		43 FA 14 3F A1 43 FF 9E 10 00 41 4E 4D 46 44 00
		00 00 00 00 00 00 00 00 01 00 00 01 00 00 64 00
		00 00 56 50 38 20 2C 00 00 00 70 01 00 9D 01 2A
		02 00 02 00 10 00 26 00 09 D2 E8 00 0E 60 00 FE
		FB 55 E3 FF A1 43 FF D0 A1 FF E8 50 FF E7 B4 7E
		85 1B 28 97 CC 00`
)

func containerFixture(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(strings.Join(strings.Fields(s), ""))
	if err != nil {
		t.Fatalf("decoding fixture: %v", err)
	}
	return b
}

var containerFixtures = map[string]string{
	"simple lossy":      fixtureLossy2x2,
	"simple lossless":   fixtureLossless2x2,
	"extended lossy":    fixtureExtendedLossy2x2,
	"extended lossless": fixtureExtendedLossless2x2,
	"animated":          fixtureAnim2x2,
}

func TestParserAcceptsValid2x2Fixtures(t *testing.T) {
	for name, hexData := range containerFixtures {
		t.Run(name, func(t *testing.T) {
			data := containerFixture(t, hexData)
			p, err := NewParser(data)
			if err != nil {
				t.Fatalf("NewParser rejected a valid fixture: %v", err)
			}
			f := p.Features()
			if f.Width != 2 || f.Height != 2 {
				t.Errorf("dimensions = %dx%d, want 2x2", f.Width, f.Height)
			}
			wantFrames := 1
			if name == "animated" {
				wantFrames = 2
			}
			if len(p.Frames()) != wantFrames {
				t.Errorf("frames = %d, want %d", len(p.Frames()), wantFrames)
			}
		})
	}
}

func TestParserAcceptsUnknownOddChunks(t *testing.T) {
	for _, name := range []string{"simple lossless", "extended lossy", "animated"} {
		t.Run(name, func(t *testing.T) {
			base := containerFixture(t, containerFixtures[name])
			baseFrames := len(mustParse(t, base).Frames())

			// Unknown chunk with an odd 5-byte payload plus padding; the
			// RIFF size is rewritten to match the bytes present.
			hdr := make([]byte, ChunkHeaderSize)
			binary.LittleEndian.PutUint32(hdr[0:4], FourCC('Q', 'Q', 'Q', 'Q'))
			binary.LittleEndian.PutUint32(hdr[4:8], 5)
			body := append(append([]byte(nil), base...), hdr...)
			body = append(body, 1, 2, 3, 4, 5, 0)
			binary.LittleEndian.PutUint32(body[4:8], uint32(len(body)-8))

			p := mustParse(t, body)
			if len(p.Frames()) != baseFrames {
				t.Errorf("frames = %d, want %d", len(p.Frames()), baseFrames)
			}
		})
	}
}

func mustParse(t *testing.T, data []byte) *Parser {
	t.Helper()
	p, err := NewParser(data)
	if err != nil {
		t.Fatalf("NewParser: %v", err)
	}
	return p
}

func TestParserRejectsEnlargedRIFFSize(t *testing.T) {
	for name, hexData := range containerFixtures {
		base := containerFixture(t, hexData)
		declared := binary.LittleEndian.Uint32(base[4:8])
		for _, delta := range []uint32{1, 2, 8, 0x1000} {
			data := append([]byte(nil), base...)
			binary.LittleEndian.PutUint32(data[4:8], declared+delta)
			if _, err := NewParser(data); err == nil {
				t.Errorf("%s: NewParser accepted RIFF size +%d", name, delta)
			}
		}
	}
}

func TestParserRejectsTruncatedFile(t *testing.T) {
	for name, hexData := range containerFixtures {
		base := containerFixture(t, hexData)
		for _, drop := range []int{1, 2, 3, 4, 8} {
			data := base[:len(base)-drop]
			if _, err := NewParser(data); err == nil {
				t.Errorf("%s: NewParser accepted file truncated by %d bytes", name, drop)
			}
		}
	}
}

func TestParserRejectsTruncatedTrailingChunk(t *testing.T) {
	for name, hexData := range containerFixtures {
		base := containerFixture(t, hexData)
		// Header declares 64 payload bytes, only 3 are present, and the RIFF
		// size matches the bytes present.
		hdr := make([]byte, ChunkHeaderSize)
		binary.LittleEndian.PutUint32(hdr[0:4], FourCC('T', 'R', 'N', 'C'))
		binary.LittleEndian.PutUint32(hdr[4:8], 64)
		data := append(append([]byte(nil), base...), hdr...)
		data = append(data, 1, 2, 3, 0)
		binary.LittleEndian.PutUint32(data[4:8], uint32(len(data)-8))
		if _, err := NewParser(data); err == nil {
			t.Errorf("%s: NewParser accepted a trailing chunk declaring 64 bytes with 3 present", name)
		}
	}
}

func TestParserRejectsMissingPadding(t *testing.T) {
	for name, hexData := range containerFixtures {
		base := containerFixture(t, hexData)
		// Odd-sized chunk at the end without its padding byte.
		hdr := make([]byte, ChunkHeaderSize)
		binary.LittleEndian.PutUint32(hdr[0:4], FourCC('O', 'D', 'D', 'X'))
		binary.LittleEndian.PutUint32(hdr[4:8], 5)
		data := append(append([]byte(nil), base...), hdr...)
		data = append(data, 1, 2, 3, 4, 5)
		binary.LittleEndian.PutUint32(data[4:8], uint32(len(data)-8))
		if _, err := NewParser(data); err == nil {
			t.Errorf("%s: NewParser accepted an odd chunk without padding", name)
		}
	}
}

func TestParserRejectsTruncatedANMFSubChunk(t *testing.T) {
	base := containerFixture(t, fixtureAnim2x2)

	// Locate the first ANMF chunk and shorten its VP8 sub-chunk declaration
	// so it promises more than the frame contains. The ANMF and RIFF sizes
	// are left self-consistent, so only the inner promise is violated.
	pos := RIFFHeaderSize
	for pos+ChunkHeaderSize <= len(base) {
		size := int(binary.LittleEndian.Uint32(base[pos+4 : pos+8]))
		if FourCCString(binary.LittleEndian.Uint32(base[pos:pos+4])) == "ANMF" {
			// Sub-chunk header sits after the 16-byte ANMF payload header.
			sub := pos + ChunkHeaderSize + ANMFChunkSize
			binary.LittleEndian.PutUint32(base[sub+4:sub+8], uint32(size))
			// Drop the second ANMF chunk so the file ends at the first one.
			end := pos + ChunkHeaderSize + size
			if size%2 != 0 {
				end++
			}
			data := append([]byte(nil), base[:end]...)
			binary.LittleEndian.PutUint32(data[4:8], uint32(len(data)-8))
			if _, err := NewParser(data); err == nil {
				t.Error("NewParser accepted an ANMF sub-chunk that promises more than the frame holds")
			}
			// A frame without an image bitstream is also incomplete.
			noImage := append([]byte(nil), base[:end]...)
			copy(noImage[sub:sub+4], "ZZZZ")
			binary.LittleEndian.PutUint32(noImage[4:8], uint32(len(noImage)-8))
			if _, err := NewParser(noImage); err == nil {
				t.Error("NewParser accepted an ANMF frame without an image bitstream")
			}
			return
		}
		pos += ChunkHeaderSize + size
		if size%2 != 0 {
			pos++
		}
	}
	t.Fatal("no ANMF chunk found in fixture")
}
