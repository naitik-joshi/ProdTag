// Package starter synthesizes a small set of original sounds, so a new user
// hears something straight away and nothing has to be licensed or downloaded.
package starter

import (
	"encoding/binary"
	"math"
)

const sampleRate = 44100

// Sound is one starter sound and the rule it is meant for.
type Sound struct {
	ID, Name            string
	RuleName, EventType string
	render              func() []float64
}

var Pack = []Sound{
	{"starter-level-up", "Level up", "Tests passed", "test_success", levelUp},
	{"starter-womp-womp", "Womp womp", "Tests failed", "test_failure", wompWomp},
	{"starter-clean-chime", "Clean chime", "Build finished", "build_success", cleanChime},
	{"starter-wrong-answer", "Wrong answer", "Build broke", "build_failure", wrongAnswer},
	{"starter-rubber-stamp", "Rubber stamp", "Committed", "git_commit_success", rubberStamp},
	{"starter-air-horn", "Air horn", "Pushed", "git_push_success", airHorn},
}

// WAV renders the sound as 16-bit mono PCM.
func (sound Sound) WAV() []byte {
	samples := sound.render()
	size := uint32(len(samples) * 2)
	data := make([]byte, 0, 44+len(samples)*2)
	data = append(data, "RIFF"...)
	data = binary.LittleEndian.AppendUint32(data, 36+size)
	data = append(data, "WAVEfmt "...)
	data = binary.LittleEndian.AppendUint32(data, 16)
	data = binary.LittleEndian.AppendUint16(data, 1)
	data = binary.LittleEndian.AppendUint16(data, 1)
	data = binary.LittleEndian.AppendUint32(data, sampleRate)
	data = binary.LittleEndian.AppendUint32(data, sampleRate*2)
	data = binary.LittleEndian.AppendUint16(data, 2)
	data = binary.LittleEndian.AppendUint16(data, 16)
	data = append(data, "data"...)
	data = binary.LittleEndian.AppendUint32(data, size)

	peak, energy := 0.0, 0.0
	for _, sample := range samples {
		peak = math.Max(peak, math.Abs(sample))
		energy += sample * sample
	}
	// Aim for similar loudness across the pack without ever clipping.
	gain := math.Min(0.89/peak, 0.17/math.Sqrt(energy/float64(len(samples))))
	for _, sample := range samples {
		data = binary.LittleEndian.AppendUint16(data, uint16(int16(sample*gain*32767)))
	}
	return data
}

// DurationMs is the length of the rendered sound.
func (sound Sound) DurationMs() int64 { return int64(len(sound.render())) * 1000 / sampleRate }

type track []float64

func newTrack(seconds float64) track { return make(track, int(seconds*sampleRate)) }

// add mixes voice into the track. voice receives the time since its start.
func (out track) add(start, length float64, voice func(t float64) float64) {
	first := int(start * sampleRate)
	for i := 0; i < int(length*sampleRate) && first+i < len(out); i++ {
		out[first+i] += voice(float64(i) / sampleRate)
	}
}

// envelope is a quick fade-in, an exponential decay and a short fade-out that
// avoids a click at the end.
func envelope(t, length, attack, decay float64) float64 {
	return math.Min(t/attack, 1) * math.Exp(-t*decay) * math.Min((length-t)/0.012, 1)
}

func sine(phase float64) float64 { return math.Sin(2 * math.Pi * phase) }

// harmonics sums partials whose strength falls off as 1/n^tilt: a low tilt is
// bright and brassy, a high one is mellow. It never aliases.
func harmonics(phase, tilt float64, count int) float64 {
	sum := 0.0
	for n := 1; n <= count; n++ {
		sum += sine(phase*float64(n)) / math.Pow(float64(n), tilt)
	}
	return sum
}

func levelUp() []float64 {
	out := newTrack(0.85)
	for i, note := range []float64{523.25, 659.25, 783.99, 1046.5} {
		length, decay := 0.16, 9.0
		if i == 3 {
			length, decay = 0.6, 6.0
		}
		out.add(float64(i)*0.075, length, func(t float64) float64 {
			return harmonics(note*t, 1.8, 6) * envelope(t, length, 0.004, decay)
		})
	}
	return out
}

func wompWomp() []float64 {
	out := newTrack(1.75)
	start := 0.0
	for i, note := range []float64{233.08, 220, 207.65, 196} {
		length := 0.3
		if i == 3 {
			length = 0.8
		}
		phase := 0.0
		out.add(start, length, func(t float64) float64 {
			bend := 1 - 0.035*math.Exp(-t*18)
			if length > 0.5 {
				bend *= 1 + 0.022*sine(5.5*t) - 0.05*t
			}
			phase += note * bend / sampleRate
			// The filter closing on each note is what says "womp".
			tilt := 1.1 + 1.3*math.Min(t/length, 1)
			return harmonics(phase, tilt, 14) * envelope(t, length, 0.02, 1.2)
		})
		start += 0.31
	}
	return out
}

func cleanChime() []float64 {
	out := newTrack(1.1)
	for i, note := range []float64{783.99, 1174.66} {
		out.add(float64(i)*0.13, 0.95, func(t float64) float64 {
			bell := sine(note*t) + 0.45*sine(note*2.01*t)*math.Exp(-t*4) + 0.2*sine(note*3.98*t)*math.Exp(-t*9)
			return bell * envelope(t, 0.95, 0.003, 4.5)
		})
	}
	return out
}

func wrongAnswer() []float64 {
	out := newTrack(0.62)
	for i, length := range []float64{0.17, 0.36} {
		out.add(float64(i)*0.23, length, func(t float64) float64 {
			return (harmonics(116.5*t, 0.9, 16) + harmonics(123.5*t, 0.9, 16)) * envelope(t, length, 0.005, 1.5)
		})
	}
	return out
}

func rubberStamp() []float64 {
	out := newTrack(0.28)
	phase, noise := 0.0, uint32(0x2545F491)
	out.add(0, 0.28, func(t float64) float64 {
		phase += (75 + 190*math.Exp(-t*38)) / sampleRate
		noise ^= noise << 13
		noise ^= noise >> 17
		noise ^= noise << 5
		click := (float64(noise)/math.MaxUint32*2 - 1) * math.Exp(-t*190) * 0.5
		return (sine(phase) + click) * envelope(t, 0.28, 0.001, 13)
	})
	return out
}

func airHorn() []float64 {
	out := newTrack(1.5)
	for i, length := range []float64{0.13, 0.13, 0.95} {
		start := []float64{0, 0.19, 0.38}[i]
		var phases [3]float64
		out.add(start, length, func(t float64) float64 {
			rise := 1 - 0.06*math.Exp(-t*30)
			fall := 1 - 0.1*math.Max(0, t-length+0.14)/0.14
			sum := 0.0
			for voice, note := range [3]float64{466.16, 554.37, 698.46} {
				phases[voice] += note * rise * fall / sampleRate
				sum += harmonics(phases[voice], 0.95, 12)
			}
			return sum * envelope(t, length, 0.008, 0.4)
		})
	}
	return out
}
