package mux

import (
	"encoding/binary"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/deepteams/webp/internal/container"
)

// Fixed 2x2 WebP files used by the container-integrity tests. They were
// produced by this encoder and then frozen so that the tests do not depend on
// encoder output changing.
const (
	// fixtureLossy2x2, 84 bytes
	fixtureLossy2x2 = `
		52 49 46 46 4C 00 00 00 57 45 42 50 56 50 38 20
		3F 00 00 00 B0 01 00 9D 01 2A 02 00 02 00 02 00
		34 25 B0 02 74 00 C9 A1 77 00 00 FE F1 BB 95 DE
		4B 70 39 9F 44 B5 CC 5A D8 53 9D D1 B5 B2 4B EA
		52 6B 5F 71 4F A9 2C 7E 50 49 A3 23 0D 19 DB 2D
		11 B0 00 00
	`

	// fixtureLossless2x2, 60 bytes
	fixtureLossless2x2 = `
		52 49 46 46 34 00 00 00 57 45 42 50 56 50 38 4C
		27 00 00 00 2F 01 40 00 10 1F 20 10 20 AC 39 77
		66 43 20 90 64 FE E8 02 11 A4 4D F6 A7 DA E4 F9
		0F 7C 70 55 1C 1F 48 88 E8 7F 08 00
	`

	// fixtureExtendedLossy2x2, 138 bytes
	fixtureExtendedLossy2x2 = `
		52 49 46 46 82 00 00 00 57 45 42 50 56 50 38 58
		0A 00 00 00 2C 00 00 00 01 00 00 01 00 00 49 43
		43 50 04 00 00 00 69 63 63 21 56 50 38 20 3F 00
		00 00 B0 01 00 9D 01 2A 02 00 02 00 02 00 34 25
		B0 02 74 00 C9 A1 77 00 00 FE F1 BB 95 DE 4B 70
		39 9F 44 B5 CC 5A D8 53 9D D1 B5 B2 4B EA 52 6B
		5F 71 4F A9 2C 7E 50 49 A3 23 0D 19 DB 2D 11 B0
		00 00 45 58 49 46 04 00 00 00 65 78 69 66 58 4D
		50 20 04 00 00 00 78 6D 70 21
	`

	// fixtureExtendedLossless2x2, 114 bytes
	fixtureExtendedLossless2x2 = `
		52 49 46 46 6A 00 00 00 57 45 42 50 56 50 38 58
		0A 00 00 00 3C 00 00 00 01 00 00 01 00 00 49 43
		43 50 04 00 00 00 69 63 63 21 56 50 38 4C 27 00
		00 00 2F 01 40 00 10 1F 20 10 20 AC 39 77 66 43
		20 90 64 FE E8 02 11 A4 4D F6 A7 DA E4 F9 0F 7C
		70 55 1C 1F 48 88 E8 7F 08 00 45 58 49 46 04 00
		00 00 65 78 69 66 58 4D 50 20 04 00 00 00 78 6D
		70 21
	`

	// fixtureAnim2x2, 198 bytes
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
		85 1B 28 97 CC 00
	`
)

func fixtureBytes(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(strings.Join(strings.Fields(s), ""))
	if err != nil {
		t.Fatalf("decoding fixture: %v", err)
	}
	return b
}

// riffSize returns the RIFF size field.
func riffSize(data []byte) uint32 {
	return binary.LittleEndian.Uint32(data[4:8])
}

// withRIFFSize returns a copy of data with the RIFF size field replaced.
func withRIFFSize(data []byte, size uint32) []byte {
	out := append([]byte(nil), data...)
	binary.LittleEndian.PutUint32(out[4:8], size)
	return out
}

// dropTail returns a copy of data without its last n bytes.
func dropTail(data []byte, n int) []byte {
	return append([]byte(nil), data[:len(data)-n]...)
}

// appendChunk returns a copy of data with a chunk appended. The chunk header
// declares declaredSize, while payload supplies the actual bytes. The RIFF
// size is rewritten to cover exactly the bytes present (padding included), so
// only the chunk's own declaration is violated.
func appendChunk(data []byte, id string, declaredSize uint32, payload []byte) []byte {
	out := append([]byte(nil), data...)
	hdr := make([]byte, container.ChunkHeaderSize)
	binary.LittleEndian.PutUint32(hdr[0:4], fourCCFromString(id))
	binary.LittleEndian.PutUint32(hdr[4:8], declaredSize)
	out = append(out, hdr...)
	out = append(out, payload...)
	if len(payload)%2 != 0 {
		out = append(out, 0)
	}
	binary.LittleEndian.PutUint32(out[4:8], uint32(len(out)-8))
	return out
}

// appendUnpaddedChunk returns a copy of data with an odd-sized chunk appended
// without its padding byte, so the padding is the only thing missing.
func appendUnpaddedChunk(data []byte, id string, payload []byte) []byte {
	out := append([]byte(nil), data...)
	hdr := make([]byte, container.ChunkHeaderSize)
	binary.LittleEndian.PutUint32(hdr[0:4], fourCCFromString(id))
	binary.LittleEndian.PutUint32(hdr[4:8], uint32(len(payload)))
	out = append(out, hdr...)
	out = append(out, payload...)
	binary.LittleEndian.PutUint32(out[4:8], uint32(len(out)-8))
	return out
}

func fourCCFromString(id string) uint32 {
	return uint32(id[0]) | uint32(id[1])<<8 | uint32(id[2])<<16 | uint32(id[3])<<24
}

// buildAnim2x2 builds a 2x2 animated file with a single ANMF frame whose
// payload is frameSubChunks. The ANMF and RIFF declared sizes match the bytes
// actually written, so any truncation lives strictly inside the frame.
func buildAnim2x2(frameSubChunks []byte) []byte {
	vp8x := make([]byte, container.VP8XChunkSize)
	vp8x[0] = byte(flagAnimation)
	putLE24(vp8x[4:7], 2-1)
	putLE24(vp8x[7:10], 2-1)

	anmfHdr := make([]byte, container.ANMFChunkSize)
	putLE24(anmfHdr[6:9], 2-1)
	putLE24(anmfHdr[9:12], 2-1)
	putLE24(anmfHdr[12:15], 100)

	payload := append(append([]byte(nil), anmfHdr...), frameSubChunks...)
	body := []byte("WEBP")
	body = appendChunk(body, "VP8X", container.VP8XChunkSize, vp8x)
	body = appendChunk(body, "ANIM", container.ANIMChunkSize, make([]byte, container.ANIMChunkSize))
	body = appendChunk(body, "ANMF", uint32(len(payload)), payload)
	return withRIFFSize(body, uint32(len(body)-8))
}

// --- Valid fixtures stay readable ---

func TestDemuxAcceptsValid2x2Fixtures(t *testing.T) {
	tests := []struct {
		name     string
		hex      string
		format   Format
		frames   int
		anim     bool
		icc      string
		exif     string
		xmp      string
		wantLoop int
	}{
		{name: "simple lossy", hex: fixtureLossy2x2, format: FormatLossy, frames: 1},
		{name: "simple lossless", hex: fixtureLossless2x2, format: FormatLossless, frames: 1},
		{name: "extended lossy", hex: fixtureExtendedLossy2x2, format: FormatExtended, frames: 1,
			icc: "icc!", exif: "exif", xmp: "xmp!"},
		{name: "animated", hex: fixtureAnim2x2, format: FormatExtended, frames: 2, anim: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := fixtureBytes(t, tt.hex)
			d, err := NewDemuxer(data)
			if err != nil {
				t.Fatalf("NewDemuxer rejected a valid fixture: %v", err)
			}
			feat := d.GetFeatures()
			if feat.Width != 2 || feat.Height != 2 {
				t.Errorf("dimensions = %dx%d, want 2x2", feat.Width, feat.Height)
			}
			if feat.Format != tt.format {
				t.Errorf("format = %v, want %v", feat.Format, tt.format)
			}
			if feat.HasAnimation != tt.anim {
				t.Errorf("HasAnimation = %v, want %v", feat.HasAnimation, tt.anim)
			}
			if d.NumFrames() != tt.frames {
				t.Errorf("NumFrames = %d, want %d", d.NumFrames(), tt.frames)
			}
			for _, check := range []struct {
				id   ChunkID
				want string
				have bool
			}{
				{FourCCICCP, tt.icc, tt.icc != ""},
				{FourCCEXIF, tt.exif, tt.exif != ""},
				{FourCCXMP, tt.xmp, tt.xmp != ""},
			} {
				got, err := d.GetChunk(check.id)
				if !check.have {
					if err != ErrChunkNotFound {
						t.Errorf("GetChunk(%s): expected ErrChunkNotFound, got %v", fourCCString(check.id), err)
					}
					continue
				}
				if err != nil {
					t.Fatalf("GetChunk(%s): %v", fourCCString(check.id), err)
				}
				if string(got) != check.want {
					t.Errorf("chunk %s = %q, want %q", fourCCString(check.id), got, check.want)
				}
			}
			if tt.frames == 2 {
				fi, _ := d.Frame(0)
				if fi.Duration != 100 {
					t.Errorf("frame 0 duration = %d, want 100", fi.Duration)
				}
				fi, _ = d.Frame(1)
				if fi.Duration != 100 || fi.Width != 2 || fi.Height != 2 {
					t.Errorf("frame 1 = %dx%d dur %d, want 2x2 dur 100", fi.Width, fi.Height, fi.Duration)
				}
			}
		})
	}
}

// Unknown chunks, even and odd sized, stay readable both in simple and
// extended files.
func TestDemuxAcceptsUnknownAndOddChunks(t *testing.T) {
	tests := []struct {
		name string
		base string
	}{
		{"simple lossless", fixtureLossless2x2},
		{"extended lossy", fixtureExtendedLossy2x2},
		{"animated", fixtureAnim2x2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base := fixtureBytes(t, tt.base)
			baseFrames, err := NewDemuxer(base)
			if err != nil {
				t.Fatalf("baseline: %v", err)
			}
			// "ZZZZ" with 4 bytes (even), then "QQQQ" with 5 bytes (odd,
			// followed by its padding byte).
			withEven := appendChunk(base, "ZZZZ", 4, []byte{1, 2, 3, 4})
			withOdd := appendChunk(appendChunk(base, "ZZZZ", 4, []byte{1, 2, 3, 4}), "QQQQ", 5, []byte{1, 2, 3, 4, 5})
			for name, data := range map[string][]byte{"even": withEven, "odd+padded": withOdd} {
				d, err := NewDemuxer(data)
				if err != nil {
					t.Fatalf("%s: NewDemuxer rejected a valid unknown chunk: %v", name, err)
				}
				if d.NumFrames() != baseFrames.NumFrames() {
					t.Errorf("%s: NumFrames = %d, want %d", name, d.NumFrames(), baseFrames.NumFrames())
				}
				if got, want := d.GetFeatures(), baseFrames.GetFeatures(); got != want {
					t.Errorf("%s: features %+v, want %+v", name, got, want)
				}
			}
		})
	}
}

// --- Incomplete data is rejected ---

// An RIFF size larger than the bytes delivered promises data that is not
// there; the readable prefix must not be reported as a complete file.
func TestDemuxRejectsEnlargedRIFFSize(t *testing.T) {
	fixtures := map[string]string{
		"simple lossy":    fixtureLossy2x2,
		"simple lossless": fixtureLossless2x2,
		"extended lossy":  fixtureExtendedLossy2x2,
		"animated":        fixtureAnim2x2,
	}
	deltas := []uint32{1, 2, 8, 0x1000, 0xFFFFFFF0}
	for fname, hexData := range fixtures {
		base := fixtureBytes(t, hexData)
		for _, delta := range deltas {
			if uint64(riffSize(base))+uint64(delta) > 0xFFFFFFFF {
				continue
			}
			data := withRIFFSize(base, riffSize(base)+delta)
			if _, err := NewDemuxer(data); err == nil {
				t.Errorf("%s: NewDemuxer accepted RIFF size %d (+%d) for a %d-byte file",
					fname, riffSize(data), delta, len(data))
			}
		}
	}
}

// Truncating tail bytes leaves the last chunk's promise unfulfilled even
// though earlier chunks, including complete frames, are readable.
func TestDemuxRejectsTruncatedFile(t *testing.T) {
	fixtures := map[string]string{
		"simple lossy":    fixtureLossy2x2,
		"simple lossless": fixtureLossless2x2,
		"extended lossy":  fixtureExtendedLossy2x2,
		"animated":        fixtureAnim2x2,
	}
	for fname, hexData := range fixtures {
		base := fixtureBytes(t, hexData)
		for _, drop := range []int{1, 2, 3, 4, 8, len(base) / 2} {
			if len(base)-drop < container.RIFFHeaderSize {
				continue
			}
			data := dropTail(base, drop)
			if _, err := NewDemuxer(data); err == nil {
				t.Errorf("%s: NewDemuxer accepted file truncated by %d bytes", fname, drop)
			}
		}
	}
}

// A trailing block that declares more payload than it contains must fail even
// when the RIFF size matches the bytes present and complete frames exist.
func TestDemuxRejectsTruncatedTrailingChunk(t *testing.T) {
	fixtures := map[string]string{
		"simple lossly":   fixtureLossy2x2,
		"simple lossless": fixtureLossless2x2,
		"extended lossy":  fixtureExtendedLossy2x2,
		"animated":        fixtureAnim2x2,
	}
	for fname, hexData := range fixtures {
		base := fixtureBytes(t, hexData)
		// Header promises 64 bytes, only 3 delivered.
		data := appendChunk(base, "TRNC", 64, []byte{1, 2, 3})
		if _, err := NewDemuxer(data); err == nil {
			t.Errorf("%s: NewDemuxer accepted a trailing chunk declaring 64 bytes with 3 present", fname)
		}
		// Header promises an even 4 bytes, only 2 delivered.
		data = appendChunk(base, "TRNC", 4, []byte{1, 2})
		if _, err := NewDemuxer(data); err == nil {
			t.Errorf("%s: NewDemuxer accepted a trailing chunk declaring 4 bytes with 2 present", fname)
		}
	}
}

// A chunk with an odd payload must be followed by its padding byte; omitting
// it leaves one byte of the chunk promise unfulfilled.
func TestDemuxRejectsMissingChunkPadding(t *testing.T) {
	fixtures := map[string]string{
		"simple lossy":   fixtureLossy2x2,
		"extended lossy": fixtureExtendedLossy2x2,
		"animated":       fixtureAnim2x2,
	}
	for fname, hexData := range fixtures {
		base := fixtureBytes(t, hexData)
		// 5-byte payload, no padding byte. The RIFF size covers exactly the
		// bytes present, so only the padding is missing.
		data := appendUnpaddedChunk(base, "ODDX", []byte{1, 2, 3, 4, 5})
		if _, err := NewDemuxer(data); err == nil {
			t.Errorf("%s: NewDemuxer accepted an odd chunk without its padding byte", fname)
		}
	}
}

// Truncation inside ANMF: the frame's own sub-chunk promise is unfulfilled
// while the outer ANMF and RIFF sizes are self-consistent.
func TestDemuxRejectsTruncatedANMF(t *testing.T) {
	validVP8 := makeVP8Keyframe(2, 2) // 10 bytes, even

	tests := []struct {
		name      string
		subChunks func() []byte
	}{
		{
			// Sub-chunk header declares 46 bytes, only 10 delivered.
			"declared larger than frame", func() []byte {
				hdr := make([]byte, container.ChunkHeaderSize)
				binary.LittleEndian.PutUint32(hdr[0:4], FourCCVP8)
				binary.LittleEndian.PutUint32(hdr[4:8], 46)
				return append(hdr, validVP8...)
			},
		},
		{
			// A complete VP8 sub-chunk followed by a truncated unknown
			// sub-chunk: header declares 6, 2 delivered.
			"truncated trailing sub-chunk", func() []byte {
				out := frameSubChunk(FourCCVP8, validVP8)
				hdr := make([]byte, container.ChunkHeaderSize)
				binary.LittleEndian.PutUint32(hdr[0:4], fourCCFromString("JUNK"))
				binary.LittleEndian.PutUint32(hdr[4:8], 6)
				return append(out, append(hdr, 1, 2)...)
			},
		},
		{
			// The final odd-sized VP8 sub-chunk is missing its padding byte.
			"missing sub-chunk padding", func() []byte {
				odd := append(append([]byte(nil), validVP8...), 0)
				return frameSubChunk(FourCCVP8, odd) // 8+11, no pad
			},
		},
		{
			// A frame that carries only an ALPH sub-chunk has no image.
			"alpha without bitstream", func() []byte {
				return frameSubChunk(FourCCALPH, []byte{0, 0})
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := buildAnim2x2(tt.subChunks())
			if _, err := NewDemuxer(data); err == nil {
				t.Errorf("NewDemuxer accepted an incomplete ANMF frame (%s)", tt.name)
			}
		})
	}
}

// frameSubChunk wraps payload in a complete, padded sub-chunk.
func frameSubChunk(id ChunkID, payload []byte) []byte {
	hdr := make([]byte, container.ChunkHeaderSize)
	binary.LittleEndian.PutUint32(hdr[0:4], id)
	binary.LittleEndian.PutUint32(hdr[4:8], uint32(len(payload)))
	out := append(hdr, payload...)
	if len(payload)%2 != 0 {
		out = append(out, 0)
	}
	return out
}
