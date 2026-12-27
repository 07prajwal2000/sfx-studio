package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"math/cmplx"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Audio struct{ L, R []float64 }

func (a *Audio) grow(n int) {
	if n > len(a.L) {
		a.L = append(a.L, make([]float64, n-len(a.L))...)
		a.R = append(a.R, make([]float64, n-len(a.R))...)
	}
}

func (a *Audio) peak() (p float64) {
	for i := range a.L {
		p = math.Max(p, math.Max(math.Abs(a.L[i]), math.Abs(a.R[i])))
	}
	return
}

func (a *Audio) mono() []float64 {
	m := make([]float64, len(a.L))
	for i := range m {
		m[i] = (a.L[i] + a.R[i]) / 2
	}
	return m
}

func ffmpeg(stdin []byte, args ...string) ([]byte, error) {
	cmd := exec.Command("ffmpeg", append([]string{"-hide_banner", "-loglevel", "error", "-y"}, args...)...)
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		if errb.Len() > 0 {
			return nil, fmt.Errorf("ffmpeg: %s", strings.TrimSpace(errb.String()))
		}
		return nil, fmt.Errorf("ffmpeg (must be installed and on PATH): %w", err)
	}
	return out.Bytes(), nil
}

func decode(path string) (*Audio, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, err
	}
	b, err := ffmpeg(nil, "-i", "file:"+path, "-f", "f32le", "-ac", "2", "-ar", fmt.Sprint(SR), "-")
	if err != nil {
		return nil, err
	}
	a := &Audio{}
	for i := 0; i+8 <= len(b); i += 8 {
		a.L = append(a.L, float64(math.Float32frombits(binary.LittleEndian.Uint32(b[i:]))))
		a.R = append(a.R, float64(math.Float32frombits(binary.LittleEndian.Uint32(b[i+4:]))))
	}
	if len(a.L) == 0 {
		return nil, fmt.Errorf("%s has no audio", path)
	}
	return a, nil
}

var formats = map[string][]string{
	".wav": nil,
	".ogg": {"-c:a", "libvorbis", "-q:a", "5"},
	".mp3": {"-c:a", "libmp3lame", "-q:a", "2"},
}

func (a *Audio) write(path string, mono bool) error {
	codec, ok := formats[strings.ToLower(filepath.Ext(path))]
	if !ok {
		return fmt.Errorf("%s: output must end in .ogg, .mp3 or .wav", path)
	}
	ch := [][]float64{a.L, a.R}
	if mono {
		ch = [][]float64{a.mono()}
	}
	pcm := make([]byte, 0, len(a.L)*2*len(ch))
	for i := range a.L {
		for _, c := range ch {
			v := math.Round(math.Max(-1, math.Min(1, c[i])) * 32767)
			pcm = binary.LittleEndian.AppendUint16(pcm, uint16(int16(v)))
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if codec != nil {
		args := []string{"-f", "s16le", "-ar", fmt.Sprint(SR), "-ac", fmt.Sprint(len(ch)), "-i", "-"}
		args = append(args, codec...)
		_, err := ffmpeg(pcm, append(args, "-fflags", "+bitexact", "-flags:a", "+bitexact", "file:"+path)...)
		return err
	}
	var b bytes.Buffer
	n := uint16(len(ch))
	b.WriteString("RIFF")
	binary.Write(&b, binary.LittleEndian, uint32(36+len(pcm)))
	b.WriteString("WAVEfmt ")
	binary.Write(&b, binary.LittleEndian, struct {
		Size       uint32
		Fmt, Ch    uint16
		Rate, Bps  uint32
		Align, Bit uint16
	}{16, 1, n, SR, SR * 2 * uint32(n), 2 * n, 16})
	b.WriteString("data")
	binary.Write(&b, binary.LittleEndian, uint32(len(pcm)))
	b.Write(pcm)
	return os.WriteFile(path, b.Bytes(), 0o644)
}

// Report stands in for ears: agents cannot listen.
type Report struct {
	Duration   float64            `json:"duration_s"`
	PeakDB     float64            `json:"peak_db"`
	LoudestDB  float64            `json:"loudest_50ms_db"`
	Clipped    int                `json:"clipped_samples"`
	PeakAt     float64            `json:"peak_at_s"`
	Impact     *float64           `json:"impact_s,omitempty"`
	Attack     float64            `json:"attack_s"`
	Brightness float64            `json:"brightness_hz"`
	Bands      map[string]float64 `json:"band_percent"`
	Seam       *Seam              `json:"loop_seam,omitempty"`
	Image      string             `json:"spectrogram,omitempty"`
}

// Seam compares the loop join with every other sample step and bar line. Below 100 means changes at least as
// large happen inside the music itself, so the join does not stand out.
type Seam struct {
	Step float64 `json:"step_percentile"`
	Tone float64 `json:"tone_change_percentile"`
}

func (a *Audio) seam(bar float64) *Seam {
	x := a.mono()
	n := len(x)
	rank := func(v float64, all []float64) float64 {
		c := 0
		for _, o := range all {
			if o < v {
				c++
			}
		}
		return math.Round(1000*float64(c)/float64(len(all))) / 10
	}
	steps := make([]float64, n)
	for i := range x {
		steps[i] = math.Abs(x[i] - x[(i+n-1)%n])
	}
	spec := func(s int) []float64 { // circular, so it can straddle the join
		buf := make([]complex128, fftN)
		for i := range buf {
			buf[i] = complex(x[((s+i)%n+n)%n]*(0.5-0.5*math.Cos(2*math.Pi*float64(i)/fftN)), 0)
		}
		fft(buf)
		m := make([]float64, fftN/2)
		for k := range m {
			m[k] = math.Log10(cmplx.Abs(buf[k]) + 1e-3)
		}
		return m
	}
	change := func(c int) (d float64) { // spectrum just before c against just after
		p, q := spec(c-fftN), spec(c)
		for k := range p {
			d += math.Abs(p[k] - q[k])
		}
		return
	}
	var all []float64
	for b := 1.0; b*bar < float64(n)-1; b++ {
		all = append(all, change(int(b*bar)))
	}
	return &Seam{rank(steps[0], steps), rank(change(0), all)}
}

const fftN, hop = 1024, 256

func db(x float64) float64 { return math.Round(200*math.Log10(math.Max(x, 1e-6))) / 10 }
func ms(i int) float64     { return math.Round(float64(i)/SR*1000) / 1000 }

func analyse(a *Audio) (Report, [][]float64) {
	x := a.mono()
	rep := Report{Duration: ms(len(x)), PeakDB: db(a.peak())}
	pi, p := 0, 0.0
	for i := range x {
		if v := math.Max(math.Abs(a.L[i]), math.Abs(a.R[i])); v > p {
			pi, p = i, v
		}
		if math.Max(math.Abs(a.L[i]), math.Abs(a.R[i])) >= 0.9999 {
			rep.Clipped++
		}
	}
	rep.PeakAt = ms(pi)
	on := pi // walk back until 5 ms stays 20 dB below the peak
	for i, quiet := pi, 0; i >= 0 && quiet < SR/200; i-- {
		if math.Abs(x[i]) > p/10 {
			on, quiet = i, 0
		} else {
			quiet++
		}
	}
	rep.Attack = ms(pi - on)
	const w = SR / 20
	sum, best := 0.0, 0.0
	for i := range x {
		sum += x[i] * x[i]
		if i >= w {
			sum -= x[i-w] * x[i-w]
		}
		best = math.Max(best, sum)
	}
	rep.LoudestDB = db(math.Sqrt(best / w))

	var frames [][]float64
	var bands [4]float64
	var tot, cent float64
	for s := -fftN / 2; s < len(x); s += hop {
		buf := make([]complex128, fftN)
		for i := range buf {
			if s+i >= 0 && s+i < len(x) {
				buf[i] = complex(x[s+i]*(0.5-0.5*math.Cos(2*math.Pi*float64(i)/fftN)), 0)
			}
		}
		fft(buf)
		fr := make([]float64, fftN/2)
		for k := range fr {
			e := real(buf[k])*real(buf[k]) + imag(buf[k])*imag(buf[k])
			f := float64(k) * SR / fftN
			fr[k] = e
			tot += e
			cent += e * f
			b := 0
			for _, edge := range []float64{250, 2000, 8000} {
				if f >= edge {
					b++
				}
			}
			bands[b] += e
		}
		frames = append(frames, fr)
	}
	tot = math.Max(tot, 1e-12)
	rep.Brightness = math.Round(cent / tot)
	rep.Bands = map[string]float64{}
	for i, n := range []string{"low_under_250hz", "mid_to_2khz", "high_to_8khz", "air_over_8khz"} {
		rep.Bands[n] = math.Round(1000*bands[i]/tot) / 10
	}
	return rep, frames
}

func fft(x []complex128) {
	n := len(x)
	if n == 1 {
		return
	}
	e, o := make([]complex128, n/2), make([]complex128, n/2)
	for i := range e {
		e[i], o[i] = x[2*i], x[2*i+1]
	}
	fft(e)
	fft(o)
	for k := range e {
		t := cmplx.Rect(1, -2*math.Pi*float64(k)/float64(n)) * o[k]
		x[k], x[k+n/2] = e[k]+t, e[k]-t
	}
}

// spectrogram draws time left to right and pitch 40 Hz to 20 kHz (log) upwards over an
// 80 dB range. Grey lines mark 100 Hz, 1 kHz and 10 kHz; the red line marks the impact.
func spectrogram(path string, frames [][]float64, impact float64) error {
	const w, h = 900, 400
	top := 1e-12
	for _, f := range frames {
		for _, e := range f {
			top = math.Max(top, e)
		}
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	row := func(f float64) int { return h - 1 - int(math.Log(f/40)/math.Log(500)*(h-1)) }
	for px := range w {
		fr := frames[px*len(frames)/w]
		for py := range h {
			f := 40 * math.Pow(500, float64(h-1-py)/(h-1))
			e := fr[min(len(fr)-1, int(f*fftN/SR+0.5))]
			v := math.Max(0, 1+math.Log10(e/top+1e-12)/8)
			img.Set(px, py, color.RGBA{uint8(255 * math.Min(1, v*1.5)), uint8(255 * v * v), uint8(255 * math.Max(0.12, v*v*v*0.8)), 255})
		}
		for _, f := range []float64{100, 1000, 10000} {
			img.Set(px, row(f), color.RGBA{110, 110, 110, 255})
		}
	}
	if impact >= 0 {
		px := int(impact * SR / hop / float64(len(frames)) * w)
		for py := range h {
			img.Set(px, py, color.RGBA{255, 40, 60, 255})
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
