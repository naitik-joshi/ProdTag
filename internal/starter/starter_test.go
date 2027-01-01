package starter

import (
	"ProdTag/internal/core"
	"encoding/binary"
	"math"
	"slices"
	"testing"
)

func TestPackIsPlayableAndEvenlyLoud(t *testing.T) {
	seen := map[string]bool{}
	for _, sound := range Pack {
		if seen[sound.ID] || seen[sound.EventType] || !slices.Contains(core.SupportedEventTypes, sound.EventType) {
			t.Errorf("%s: duplicate or unsupported event %q", sound.ID, sound.EventType)
		}
		seen[sound.ID], seen[sound.EventType] = true, true

		wav := sound.WAV()
		if string(wav[:4]) != "RIFF" || int(binary.LittleEndian.Uint32(wav[4:])) != len(wav)-8 || int(binary.LittleEndian.Uint32(wav[40:])) != len(wav)-44 {
			t.Fatalf("%s: bad WAV header", sound.ID)
		}
		peak, energy, count := 0.0, 0.0, 0
		for i := 44; i < len(wav); i += 2 {
			value := float64(int16(binary.LittleEndian.Uint16(wav[i:]))) / 32768
			peak, energy, count = math.Max(peak, math.Abs(value)), energy+value*value, count+1
		}
		rms := 20 * math.Log10(math.Sqrt(energy/float64(count)))
		if peak > 0.9 || rms < -22 || rms > -14 {
			t.Errorf("%s: peak %.2f, RMS %.1f dB", sound.ID, peak, rms)
		}
		if ms := sound.DurationMs(); ms < 200 || ms > 2000 {
			t.Errorf("%s lasts %d ms", sound.ID, ms)
		}
		if last := int16(binary.LittleEndian.Uint16(wav[len(wav)-2:])); last > 400 || last < -400 {
			t.Errorf("%s ends with a click (%d)", sound.ID, last)
		}
	}
}
