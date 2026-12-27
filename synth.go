package main

import (
	"fmt"
	"hash/fnv"
	"math"
	"math/rand/v2"
	"slices"
)

const SR = 48000

// material describes how an object rings when struck.
type material struct {
	ratios []float64 // mode pitches relative to the first
	ring   float64   // ring time relative to metal
	damp   float64   // how much faster high modes die
	pitch  float64   // pitch relative to metal of the same size
	bright float64   // noise colour of a contact with it
}

var materials = map[string]material{
	"metal": {[]float64{1, 1.51, 2.37, 2.96, 4.12, 5.43, 6.79, 8.21}, 1, 0.5, 1, 1.4},
	"glass": {[]float64{1, 2.32, 4.25, 6.63, 9.38}, 0.6, 0.6, 1.9, 1.6},
	"stone": {[]float64{1, 1.83, 2.71, 3.9, 5.2}, 0.13, 0.7, 0.9, 1},
	"bone":  {[]float64{1, 2.2, 3.61, 5.3}, 0.16, 0.8, 1.2, 1.1},
	"wood":  {[]float64{1, 2.57, 4.6, 6.9}, 0.22, 1, 0.6, 0.7},
	"flesh": {[]float64{1, 1.43, 1.92, 2.6}, 0.2, 1.2, 0.3, 0.5},
}

func materialNames() []string {
	var n []string
	for k := range materials {
		n = append(n, k)
	}
	slices.Sort(n)
	return n
}

// render returns one stereo take. Take 1 is the recipe as written.
func (r *Recipe) render(take int) (*Audio, error) {
	a := &Audio{}
	for _, name := range r.layerNames() {
		l := r.Layers[name]
		x, at, err := r.renderLayer(name, l, take)
		if err != nil {
			return nil, fmt.Errorf("layers.%s: %w", name, err)
		}
		a.grow(at + len(x))
		th := (l.Pan + 1) * math.Pi / 4
		gl, gr := math.Cos(th)*math.Sqrt2, math.Sin(th)*math.Sqrt2
		for i, v := range x {
			a.L[at+i] += v * gl
			a.R[at+i] += v * gr
		}
	}
	tilt := math.Pow(2, (r.style.Brightness-0.5)*4)
	for _, ch := range [][]float64{a.L, a.R} {
		var low svf
		low.set(2000, 0.5)
		var hp svf
		hp.set(28, 0.7)
		for i, v := range ch {
			_, _, v = hp.run(v)
			lo, _, _ := low.run(v)
			ch[i] = lo + (v-lo)*tilt
		}
	}
	if r.Room > 0 {
		reverb(a, r.style.RoomSize, r.style.RoomDamp, r.Room)
	}
	p := a.peak()
	if p == 0 {
		return nil, fmt.Errorf("the sound is silent, check layer gains")
	}
	g := math.Pow(10, r.PeakDB/20) / p
	end := 0
	for i := range a.L {
		a.L[i] *= g
		a.R[i] *= g
		if math.Max(math.Abs(a.L[i]), math.Abs(a.R[i])) > 0.0005 {
			end = i + 1
		}
	}
	a.L, a.R = a.L[:end], a.R[:end]
	fade := min(end, SR/200)
	for i := range fade {
		a.L[end-1-i] *= float64(i) / float64(fade)
		a.R[end-1-i] *= float64(i) / float64(fade)
	}
	return a, nil
}

func (r *Recipe) renderLayer(name string, l Layer, take int) ([]float64, int, error) {
	h := fnv.New64a()
	h.Write([]byte(name))
	rng := rand.New(rand.NewPCG(uint64(r.Seed), h.Sum64()+uint64(take)*0x9E3779B97F4A7C15))
	vary := func(octaves float64) float64 { // random multiplier; exactly 1 for take 1
		x := rng.Float64()*2 - 1
		if take <= 1 {
			return 1
		}
		return math.Pow(2, x*octaves*r.Vary)
	}

	// Weight and force act on every layer, so they stay meaningful after edits.
	pitch := math.Pow(2, (0.5-r.Weight)*1.4)
	bright := math.Pow(2, (r.Force-0.5)*2)
	l.Decay *= math.Pow(2, (r.Weight-0.5)*1.2) * vary(0.4)
	gain := l.Gain * vary(0.5)
	pv := vary(0.3)
	at := r.Impact + l.At
	if s := vary(1); l.At > 0 { // layers on or before the impact keep their timing
		at = r.Impact + l.At*math.Pow(s, 0.3)
	}
	if l.Tuned {
		f := snap(l.Freq*pitch, r.style.Key)
		if l.FreqEnd > 0 {
			l.FreqEnd = snap(l.FreqEnd*pitch, r.style.Key)
		}
		l.Freq = f
	} else {
		l.Freq *= pitch * pv
		l.FreqEnd *= pitch * pv
	}
	cut := bright * math.Sqrt(pitch) * pv
	if l.Material != "" && l.Source != "modal" {
		cut *= materials[r.material(l)].bright
	}
	l.Cutoff *= cut
	l.CutoffEnd *= cut
	if l.Q == 0 {
		l.Q = 0.7
	}
	l.Attack = math.Max(l.Attack, 0.0004)

	var clip []float64
	if l.Source == "sample" {
		var err error
		if clip, err = r.loadClip(l, pitch*pv, take); err != nil {
			return nil, 0, err
		}
		if whole := float64(len(clip)) / SR; l.Hold == 0 || l.Attack+l.Hold+l.Decay > whole {
			l.Attack = math.Min(l.Attack, whole/2)
			l.Decay = math.Min(l.Decay, whole-l.Attack)
			l.Hold = whole - l.Attack - l.Decay
		}
	}
	total := l.Attack + l.Hold + l.Decay
	x := make([]float64, max(1, int(total*SR)))
	env := func(t float64) float64 {
		if t < l.Attack {
			u := t / l.Attack
			return u * u * (3 - 2*u)
		}
		u := (t - l.Attack - l.Hold) / l.Decay
		if u <= 0 {
			return 1
		}
		if u >= 1 {
			return 0
		}
		if l.Source == "sample" {
			return 1 - u
		}
		return math.Exp(-5*u) * (1 - u)
	}
	white := func() float64 { return rng.Float64()*2 - 1 }
	shaped := true // apply env and filter below

	switch l.Source {
	case "noise":
		for i := range x {
			x[i] = white()
		}
	case "tone":
		glide := 1.0
		if l.FreqEnd > 0 {
			glide = l.FreqEnd / l.Freq
		}
		var ph, j0, j1 float64
		const step = SR / 45
		for i := range x {
			if i%step == 0 {
				j0, j1 = j1, white()
			}
			u := float64(i%step) / step
			f := l.Freq * math.Pow(glide, float64(i)/float64(len(x)))
			if l.Jitter > 0 {
				f *= math.Pow(2, (j0+(j1-j0)*u)*l.Jitter/12)
			}
			dt := math.Min(f/SR, 0.45)
			x[i] = osc(l.Wave, ph, dt)
			ph = math.Mod(ph+dt, 1)
		}
	case "modal":
		m := materials[r.material(l)]
		f0 := l.Freq
		if !l.Tuned {
			f0 *= m.pitch
		}
		for k, ratio := range m.ratios {
			f := f0 * ratio
			amp := math.Pow(ratio, -1.1/bright) * (0.75 + 0.5*rng.Float64())
			ph := rng.Float64() * 2 * math.Pi
			if k > 0 {
				f *= 1 + 0.02*white() // no two objects are identical
			}
			if f > SR*0.45 {
				continue
			}
			rate := 6.9 / (l.Decay * m.ring * math.Pow(ratio, -m.damp))
			for i := range x {
				t := float64(i) / SR
				e := amp * math.Exp(-rate*t)
				if e < 1e-6 {
					break
				}
				x[i] += e * math.Sin(2*math.Pi*f*t+ph)
			}
		}
	case "pluck":
		n := SR / l.Freq
		buf := make([]float64, int(n)+2)
		var lp float64
		for i := range buf {
			lp += (white() - lp) * math.Min(1, 0.35*bright)
			buf[i] = lp
		}
		g := math.Pow(10, -3/(l.Freq*l.Decay))
		// The two-point average adds half a sample of delay; interpolation keeps it in tune.
		d := n - 0.5
		di := int(d)
		fr := d - float64(di)
		hist := make([]float64, len(x)+len(buf))
		copy(hist, buf)
		o := len(buf)
		for i := range x {
			p := o + i
			a := func(q int) float64 { return hist[q-di]*(1-fr) + hist[q-di-1]*fr }
			b := 0.0
			if p-1-di-1 >= 0 {
				b = a(p - 1)
			}
			hist[p] = g * 0.5 * (a(p) + b)
			x[i] = hist[p]
		}
	case "grains", "bubbles":
		shaped = false
		for range max(1, int(l.Density*total)) {
			t := rng.Float64() * total
			amp := env(t) * (0.2 + 0.8*rng.Float64()*rng.Float64())
			oct := math.Pow(2, rng.NormFloat64()*l.Spread*0.5)
			o := int(t * SR)
			if l.Source == "grains" {
				var f svf
				f.set(l.Cutoff*oct, 1.2)
				tau := 0.0015 + 0.004*rng.Float64()
				for i := 0; i < int(tau*7*SR) && o+i < len(x); i++ {
					_, b, _ := f.run(white())
					x[o+i] += amp * b * math.Exp(-float64(i)/SR/tau)
				}
				continue
			}
			// Real bubbles: small ones are higher, die faster, and chirp upwards.
			f0 := math.Min(l.Freq*oct, 12000)
			d := 0.043*f0 + 0.0014*math.Pow(f0, 1.5)
			rise := 0.1 + 0.5*rng.Float64()
			ph := 0.0
			for i := 0; o+i < len(x); i++ {
				t := float64(i) / SR
				e := math.Exp(-d * t)
				if e < 1e-4 {
					break
				}
				ph += 2 * math.Pi * math.Min(f0*(1+rise*d*t), 18000) / SR
				x[o+i] += amp * e * math.Sin(ph)
			}
		}
	case "sample":
		copy(x, clip)
	}

	var f svf
	for i := range x {
		t := float64(i) / SR
		e := 1.0
		if shaped {
			e = env(t)
		}
		if l.Filter != "" && l.Source != "grains" {
			if i%16 == 0 {
				c := l.Cutoff
				if l.CutoffEnd > 0 {
					u := t / total
					if l.Sweep == "env" { // pitch follows loudness, like air over a moving blade
						u = 1 - env(t)
					}
					c *= math.Pow(l.CutoffEnd/l.Cutoff, u)
				}
				f.set(c, l.Q)
			}
			lo, band, hi := f.run(x[i])
			x[i] = map[string]float64{"low": lo, "band": band, "high": hi}[l.Filter]
		}
		if l.Source == "modal" || l.Source == "pluck" { // these ring down by themselves
			e = math.Min(1, t/l.Attack) * (1 - t/total)
		}
		if l.Tremolo > 0 {
			e *= 1 - l.Tremolo*(0.5+0.5*math.Cos(2*math.Pi*l.TremoloRate*t))
		}
		x[i] *= e
	}

	// Equal peaks make gain mean the same thing for every source.
	p := 0.0
	for _, v := range x {
		p = math.Max(p, math.Abs(v))
	}
	if p > 0 {
		d := l.Drive * 6
		for i := range x {
			x[i] /= p
			if d > 0 {
				x[i] = math.Tanh(x[i]*d) / math.Tanh(d)
			}
			x[i] *= gain
		}
	}
	return x, max(0, int(math.Round(at*SR))), nil
}

func (r *Recipe) material(l Layer) string {
	if l.Material == "" || l.Material == "auto" {
		return r.Material
	}
	return l.Material
}

// loadClip decodes, trims, reverses and re-pitches a sample layer.
func (r *Recipe) loadClip(l Layer, pitch float64, take int) ([]float64, error) {
	var a *Audio
	var err error
	if font, ref, ok := splitFontRef(l.File); ok {
		a, err = fontClip(r.dir, font, ref, take)
	} else {
		a, err = decode(r.path(l.File))
	}
	if err != nil {
		return nil, err
	}
	src := a.mono()
	from, to := int(l.Start*SR), len(src)
	if l.End > 0 {
		to = min(to, int(l.End*SR))
	}
	if from >= to {
		return nil, fmt.Errorf("start %gs is past the end of %s (%.2fs)", l.Start, l.File, float64(len(src))/SR)
	}
	src = slices.Clone(src[from:to])
	if l.Reverse {
		slices.Reverse(src)
	}
	step := pitch * math.Pow(2, l.Pitch/12)
	if step > 1 { // remove what would alias when pitched up
		for range 2 {
			var f svf
			f.set(SR*0.45/step, 0.7)
			for i, v := range src {
				src[i], _, _ = f.run(v)
			}
		}
	}
	at := func(i int) float64 { return src[max(0, min(len(src)-1, i))] }
	out := make([]float64, max(1, int(float64(len(src))/step)))
	for i := range out {
		p := float64(i) * step
		k := int(p)
		t := p - float64(k)
		a, b, c, d := at(k-1), at(k), at(k+1), at(k+2)
		out[i] = b + 0.5*t*(c-a+t*(2*a-5*b+4*c-d+t*(3*(b-c)+d-a)))
	}
	return out, nil
}

func osc(wave string, ph, dt float64) float64 {
	blep := func(t float64) float64 { // smooths jumps to avoid harsh aliasing
		if t < dt {
			t /= dt
			return t + t - t*t - 1
		}
		if t > 1-dt {
			t = (t - 1) / dt
			return t*t + t + t + 1
		}
		return 0
	}
	switch wave {
	case "saw":
		return 2*ph - 1 - blep(ph)
	case "square":
		v := -1.0
		if ph < 0.5 {
			v = 1
		}
		return v + blep(ph) - blep(math.Mod(ph+0.5, 1))
	case "triangle":
		return 1 - 4*math.Abs(math.Mod(ph+0.25, 1)-0.5)*1
	}
	return math.Sin(2 * math.Pi * ph)
}

// svf is a state variable filter that stays stable while its cutoff moves.
type svf struct{ g, k, a, s1, s2 float64 }

func (f *svf) set(cutoff, q float64) {
	f.g = math.Tan(math.Pi * math.Min(math.Max(cutoff, 10), SR*0.45) / SR)
	f.k = 1 / q
	f.a = 1 / (1 + f.g*(f.g+f.k))
}

func (f *svf) run(x float64) (low, band, high float64) {
	high = (x - (f.g+f.k)*f.s1 - f.s2) * f.a
	band = f.g*high + f.s1
	low = f.g*band + f.s2
	f.s1 = f.g*high + band
	f.s2 = f.g*band + low
	return low, band * f.k, high
}

// reverb adds room echo, with its peak at mix times the dry peak.
func reverb(a *Audio, size, damp, mix float64) {
	dry := a.peak()
	w := roomEcho(a, size, damp)
	if wet := w.peak(); wet > 0 {
		a.grow(len(w.L))
		for i := range a.L {
			a.L[i] += w.L[i] * mix * dry / wet
			a.R[i] += w.R[i] * mix * dry / wet
		}
	}
}

// roomEcho is an 8-line feedback delay network. It returns only the echo, with a tail.
func roomEcho(a *Audio, size, damp float64) *Audio {
	rt := 0.25 + 2.5*size*size
	w := &Audio{}
	w.grow(len(a.L) + int(rt*SR))
	var line [8][]float64
	var g, lp [8]float64
	for k, d := range []float64{1433, 1601, 1867, 2053, 2251, 2399, 2617, 2797} {
		line[k] = make([]float64, int(d*(0.35+0.9*size)))
		g[k] = math.Pow(10, -3*float64(len(line[k]))/(rt*SR))
	}
	for i := range w.L {
		var inL, inR float64
		if i < len(a.L) {
			inL, inR = a.L[i], a.R[i]
		}
		var out [8]float64
		sum := 0.0
		for k := range line {
			v := line[k][i%len(line[k])]
			lp[k] += (v - lp[k]) * (1 - 0.85*damp)
			out[k] = lp[k] * g[k]
			sum += out[k]
		}
		for k := range line {
			in, sign := inL, 1.0
			if k%2 == 1 {
				in = inR
			}
			if k%4 > 1 {
				sign = -1
			}
			line[k][i%len(line[k])] = out[k] - sum/4 + in
			if k%2 == 0 {
				w.L[i] += sign * out[k]
			} else {
				w.R[i] += sign * out[k]
			}
		}
	}
	return w
}
