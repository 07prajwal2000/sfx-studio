# Recipe fields

This is the output of `sfx fields`. A `*` stands for the name of your layer or track.

## Sound

| Field | Range | Meaning |
|---|---|---|
| `weight` | 0 to 1 | 0 light and small, 0.5 neutral, 1 heavy: lower and longer |
| `force` | 0 to 1 | 0 gentle, 0.5 neutral, 1 violent: brighter and grittier |
| `vary` | 0 to 1 | how much takes 2, 3, ... differ from take 1 |
| `impact` | 0 to 5 | seconds into the file where the action lands; align it to your animation frame |
| `room` | 0 to 1 | amount of the style's shared room echo |
| `peak_db` | -40 to 0 | loudest sample, in dBFS |

## Layers

| Field | Range | Meaning |
|---|---|---|
| `layers.*.at` | -5 to 20 | start in seconds relative to impact; negative is before it |
| `layers.*.gain` | 0 to 4 | layer level (every layer is normalised first) |
| `layers.*.pan` | -1 to 1 | -1 left, 1 right |
| `layers.*.attack` | 0 to 10 | fade-in seconds |
| `layers.*.hold` | 0 to 10 | seconds at full level (sample: 0 = whole clip) |
| `layers.*.decay` | 0.001 to 20 | fade-out seconds |
| `layers.*.freq` | 0 to 20000 | Hz: tone, modal, pluck, bubbles |
| `layers.*.freq_end` | 0 to 20000 | Hz the tone glides to; 0 = no glide |
| `layers.*.jitter` | 0 to 24 | tone: random pitch wobble in semitones, for growls |
| `layers.*.tremolo` | 0 to 1 | loudness flutter depth, for wings and growls |
| `layers.*.tremolo_rate` | 0 to 200 | flutters per second |
| `layers.*.cutoff` | 0 to 20000 | filter Hz (grains: their centre pitch) |
| `layers.*.cutoff_end` | 0 to 20000 | filter Hz to sweep to; 0 = no sweep |
| `layers.*.q` | 0 to 30 | filter resonance; 0 = default 0.7 |
| `layers.*.density` | 0 to 5000 | grains, bubbles: events per second |
| `layers.*.spread` | 0 to 4 | grains, bubbles: random pitch spread in octaves |
| `layers.*.drive` | 0 to 1 | saturation |
| `layers.*.start` | 0 to 3600 | sample: trim start seconds |
| `layers.*.end` | 0 to 3600 | sample: trim end seconds; 0 = to the end |
| `layers.*.pitch` | -48 to 48 | sample: semitones |

## Music

| Field | Range | Meaning |
|---|---|---|
| `tempo` | 30 to 300 | beats per minute |
| `beats` | 2 to 12 | beats per bar |
| `humanize` | 0 to 1 | small random timing and loudness differences |
| `room` | 0 to 2 | amount of shared room echo |
| `glue` | 0 to 6 | soft saturation: louder and denser |
| `peak_db` | -40 to 0 | loudest sample, in dBFS |

## Music tracks

| Field | Range | Meaning |
|---|---|---|
| `tracks.*.volume` | 0 to 4 | level; every track is loudness-matched first |
| `tracks.*.pan` | -1 to 1 | -1 left, 1 right |
| `tracks.*.send` | 0 to 2 | how much goes to the shared room |
| `tracks.*.gate` | 0 to 1 | note length: 0.4 short, 1 connected; 0 = default 0.95 |
| `tracks.*.drum` | 0 to 127 | drum-kit key: 36 kick, 38 snare, 49 crash |
| `tracks.*.lowcut` | 0 to 20000 | remove below this Hz |
| `tracks.*.highcut` | 0 to 20000 | remove above this Hz |

## Font sounds

| Field | Range | Meaning |
|---|---|---|
| `tune` | -48 to 48 | semitones up or down; 0.01 is one cent |
| `gain` | 0 to 4 | level; 0 = default 1 |
| `release` | 0 to 20 | fade-out seconds after the note ends; 0 = default 0.3 |

## Choices

| Field | Values |
|---|---|
| `tracks.*.kit` | drum kit name or program, for drum tracks; default 0 |
| `layers.*.file` | sample path, relative to the recipe; or font.sf2#Kit:40, or font.sf2#Kit:40-45 to give each take another sound |
| `layers.*.filter` | low, high, band |
| `layers.*.material` | auto, bone, flesh, glass, metal, stone, wood |
| `layers.*.reverse` | true plays a sample backwards |
| `layers.*.source` | noise, tone, modal, pluck, grains, bubbles, sample |
| `layers.*.sweep` | time, env |
| `layers.*.tuned` | true snaps freq to the style's key |
| `layers.*.wave` | sine, triangle, saw, square |
| `material` | bone, flesh, glass, metal, stone, wood |
