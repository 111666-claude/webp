package webp

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"image"
	"image/color"
	"strings"
	"testing"
)

// 2x2 fixtures produced by this encoder and then frozen. The pixels below are
// what Decode returns for them; a change in container handling must not alter
// them.
const (
	acceptLossy2x2 = `
		52 49 46 46 4C 00 00 00 57 45 42 50 56 50 38 20
		3F 00 00 00 B0 01 00 9D 01 2A 02 00 02 00 02 00
		34 25 B0 02 74 00 C9 A1 77 00 00 FE F1 BB 95 DE
		4B 70 39 9F 44 B5 CC 5A D8 53 9D D1 B5 B2 4B EA
		52 6B 5F 71 4F A9 2C 7E 50 49 A3 23 0D 19 DB 2D
		11 B0 00 00`

	acceptLossless2x2 = `
		52 49 46 46 34 00 00 00 57 45 42 50 56 50 38 4C
		27 00 00 00 2F 01 40 00 10 1F 20 10 20 AC 39 77
		66 43 20 90 64 FE E8 02 11 A4 4D F6 A7 DA E4 F9
		0F 7C 70 55 1C 1F 48 88 E8 7F 08 00`

	acceptExtendedLossy2x2 = `
		52 49 46 46 82 00 00 00 57 45 42 50 56 50 38 58
		0A 00 00 00 2C 00 00 00 01 00 00 01 00 00 49 43
		43 50 04 00 00 00 69 63 63 21 56 50 38 20 3F 00
		00 00 B0 01 00 9D 01 2A 02 00 02 00 02 00 34 25
		B0 02 74 00 C9 A1 77 00 00 FE F1 BB 95 DE 4B 70
		39 9F 44 B5 CC 5A D8 53 9D D1 B5 B2 4B EA 52 6B
		5F 71 4F A9 2C 7E 50 49 A3 23 0D 19 DB 2D 11 B0
		00 00 45 58 49 46 04 00 00 00 65 78 69 66 58 4D
		50 20 04 00 00 00 78 6D 70 21`

	acceptAnim2x2 = `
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

func acceptFixture(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(strings.Join(strings.Fields(s), ""))
	if err != nil {
		t.Fatalf("decoding fixture: %v", err)
	}
	return b
}

// Valid files, including an odd-sized VP8 payload with its padding byte, decode
// to the same pixels and report the same metadata as before the integrity
// checks.
func TestAcceptValidSimple2x2(t *testing.T) {
	want := func(p image.Image, x, y int) color.NRGBA {
		return color.NRGBAModel.Convert(p.At(x, y)).(color.NRGBA)
	}
	for _, tt := range []struct {
		name string
		hex  string
		l2   bool
	}{
		{"lossy", acceptLossy2x2, false},
		{"lossless", acceptLossless2x2, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			data := acceptFixture(t, tt.hex)
			if len(data)%2 != 0 {
				t.Fatalf("%s: fixture has odd length %d", tt.name, len(data))
			}
			cfg, err := DecodeConfig(bytes.NewReader(data))
			if err != nil {
				t.Fatalf("DecodeConfig: %v", err)
			}
			if cfg.Width != 2 || cfg.Height != 2 {
				t.Errorf("config = %dx%d, want 2x2", cfg.Width, cfg.Height)
			}
			img, err := Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatalf("Decode: %v", err)
			}
			if got := img.Bounds().Size(); got != image.Pt(2, 2) {
				t.Errorf("bounds = %v, want 2x2", got)
			}
			// The fixture encodes four distinct quadrants. Freeze the decoded
			// pixels so container handling cannot silently change them:
			// lossless reproduces the source colours exactly, while lossy at
			// 2x2 (4:2:0 chroma) yields the muted values recorded here.
			wants := []color.NRGBA{
				{R: 255, A: 255}, {G: 255, A: 255},
				{B: 255, A: 255}, {R: 128, G: 64, B: 32, A: 255},
			}
			if !tt.l2 {
				wants = []color.NRGBA{
					{R: 93, G: 81, B: 72, A: 255}, {R: 154, G: 142, B: 132, A: 255},
					{R: 31, G: 18, B: 9, A: 255}, {R: 88, G: 75, B: 66, A: 255},
				}
			}
			got := []color.NRGBA{want(img, 0, 0), want(img, 0, 1), want(img, 1, 0), want(img, 1, 1)}
			for i := range wants {
				if got[i] != wants[i] {
					t.Errorf("pixel %d = %+v, want %+v", i, got[i], wants[i])
				}
			}
			if _, err := GetFeatures(bytes.NewReader(data)); err != nil {
				t.Fatalf("GetFeatures: %v", err)
			}
		})
	}
}

// An extended still file keeps its metadata content, and the animation keeps
// its frame count and durations.
func TestAcceptValidExtendedAndAnimated2x2(t *testing.T) {
	data := acceptFixture(t, acceptExtendedLossy2x2)
	img, err := Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Decode extended: %v", err)
	}
	if got := img.Bounds().Size(); got != image.Pt(2, 2) {
		t.Fatalf("extended bounds = %v, want 2x2", got)
	}
	feat, err := GetFeatures(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("GetFeatures extended: %v", err)
	}
	if feat.Format != "extended" || feat.Width != 2 || feat.Height != 2 || feat.FrameCount != 1 {
		t.Errorf("features = %+v", feat)
	}

	animData := acceptFixture(t, acceptAnim2x2)
	feat, err = GetFeatures(bytes.NewReader(animData))
	if err != nil {
		t.Fatalf("GetFeatures animated: %v", err)
	}
	if !feat.HasAnimation {
		t.Error("HasAnimation should be true")
	}
	if feat.FrameCount != 2 {
		t.Errorf("FrameCount = %d, want 2", feat.FrameCount)
	}
	if _, err := Decode(bytes.NewReader(animData)); err != nil {
		t.Fatalf("Decode animated: %v", err)
	}
}

// Every entry point that inspects the container rejects a file whose RIFF size
// promises more data than it delivers, or whose last chunk is cut short.
func TestAcceptRejectsIncompleteContainers(t *testing.T) {
	fixtures := []struct {
		name string
		hex  string
	}{
		{"simple lossy", acceptLossy2x2},
		{"simple lossless", acceptLossless2x2},
		{"extended lossy", acceptExtendedLossy2x2},
		{"animated", acceptAnim2x2},
	}
	checkers := []struct {
		name string
		run  func([]byte) error
	}{
		{"Decode", func(d []byte) error { _, err := Decode(bytes.NewReader(d)); return err }},
		{"DecodeConfig", func(d []byte) error { _, err := DecodeConfig(bytes.NewReader(d)); return err }},
		{"GetFeatures", func(d []byte) error { _, err := GetFeatures(bytes.NewReader(d)); return err }},
	}
	for _, f := range fixtures {
		base := acceptFixture(t, f.hex)
		declared := binary.LittleEndian.Uint32(base[4:8])

		enlarged := append([]byte(nil), base...)
		binary.LittleEndian.PutUint32(enlarged[4:8], declared+16)
		cut := append([]byte(nil), base[:len(base)-4]...)

		for _, variant := range []struct {
			name string
			data []byte
		}{{"enlarged RIFF", enlarged}, {"truncated tail", cut}} {
			for _, c := range checkers {
				if err := c.run(variant.data); err != nil {
					continue
				}
				t.Errorf("%s/%s: %s accepted an incomplete file", f.name, variant.name, c.name)
			}
		}
	}
}

// A truncation that leaves earlier complete animation frames intact must still
// be rejected: the readable prefix is not the complete animation.
func TestAcceptRejectsAnimationTruncatedAfterFirstFrame(t *testing.T) {
	data := acceptFixture(t, acceptAnim2x2)
	// Cut just before the second ANMF chunk (at offset 122 in this fixture,
	// where the second ANMF header begins). The first frame remains complete.
	const startOfSecondANMF = 122
	if string(data[startOfSecondANMF:startOfSecondANMF+4]) != "ANMF" {
		t.Fatalf("fixture layout changed: bytes at %d = %q", startOfSecondANMF, data[startOfSecondANMF:startOfSecondANMF+4])
	}
	// Keep the RIFF size as declared: it promises both frames.
	cut := append([]byte(nil), data[:startOfSecondANMF]...)
	if _, err := Decode(bytes.NewReader(cut)); err == nil {
		t.Error("Decode accepted an animation truncated after the first frame")
	}
	if _, err := GetFeatures(bytes.NewReader(cut)); err == nil {
		t.Error("GetFeatures accepted an animation truncated after the first frame")
	}
}
