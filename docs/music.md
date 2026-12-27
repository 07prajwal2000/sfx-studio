# Music

`sfx new battle -o siege.json` starts a looping battle piece to edit. It needs a [SoundFont](./getting-started#your-first-music) for its instruments.

- `order` lists the sections to play.
- `sections` have a number of `bars`, their `chords`, and an intensity that goes `from` one value `to` another.
- `tracks` have an `instrument`, or a `drum` key, or a `sound` (one of your sound recipes), and one pattern per section in `parts`.

```sh
sfx set siege.json tempo=140 tracks.organ.volume=0.8
sfx set siege.json "tracks.taiko.parts.crypt=C3 . . C3"
```

## Patterns

Bars are split by `|`, and spaces split a bar into equal steps.

| Write | To play |
|---|---|
| `1` to `15` | a scale step above the root of the chord |
| `c` | the chord |
| `D4` | that exact note |
| `x` | a hit |
| `.` | a rest |
| `-` | hold the last note |
| `^` or `_` | an octave up or down |
| `!` or `?` | an accent or a ghost note |
| `1,5` | several notes together |

## Loops and combat layers

```sh
sfx export siege.json --loops 2     # hear the point where it repeats
sfx export siege.json --stems       # synced files the game can fade in and out
```

Use OGG for loops. MP3 adds a short gap.

If you change the SoundFont, the tool stops and shows the `soundfont_sha256` value to set, so music never changes sound by accident.
