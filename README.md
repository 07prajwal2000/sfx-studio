# sfx-studio

Game sound effects from small JSON recipes that you or an AI agent can edit.

Needs Go to build and `ffmpeg` on PATH for OGG/MP3 and samples: `go build -o sfx.exe .`

```
sfx init                                      # one style.json per game
sfx new claw --material flesh -o claw.json    # describe the action
sfx set claw.json force=0.8 layers.growl.gain=0.7
sfx set claw.json material=stone -o claw-wall.json
sfx inspect claw.json --png claw.png          # for agents, which cannot listen
sfx export claw.json --takes 5                # claw-01.ogg to claw-05.ogg
sfx import bite.mp3 --source URL --license CC0
```

## Music

Real instruments come from a SoundFont, downloaded once (32 MB):

```
curl -L -o soundfonts/GeneralUser-GS.sf2 https://raw.githubusercontent.com/mrbumpy409/GeneralUser-GS/684543d5e5efaef08d02be50dcda8d552478fa60/GeneralUser-GS.sf2
```

```
sfx new battle -o siege.json
sfx set siege.json tempo=140 tracks.organ.volume=0.8 "tracks.taiko.parts.crypt=C3 . . C3"
sfx export siege.json --loops 2               # hear the loop point
sfx export siege.json --stems                 # synced files a game can fade in and out
```

A piece is an `order` of `sections` (bars, chords, intensity) and `tracks` whose `parts`
hold a pattern per section. Use OGG for loops: MP3 adds a gap.

## Editing in a browser

```
sfx ui examples/vampire                       # opens a local page; Ctrl+C stops it
```

Drag layers, move sliders, listen, edit music on a note grid, then save or export. It
writes the same files as the commands, and asks first if a file changed on disk meanwhile.
Only this computer can reach the page, and only files in the opened folder can be written.

## Your own SoundFont

`sfx font my-font.json -o my.sf2` builds one small file from instruments of other
SoundFonts, recordings (any format ffmpeg reads) and sound recipes:

```json
{
  "version": 1,
  "kind": "font",
  "name": "Vampire Game",
  "instruments": [
    "Pipe Organ",
    {"copy": "8:14", "name": "Crypt Bells"},
    {"name": "Ghost Choir", "file": "samples/moan.wav", "root": "A3", "loop": [0.6, 1.8], "release": 0.5},
    {"name": "Growls", "samples": [
      {"file": "samples/low.wav", "root": "C2"},
      {"file": "samples/high.wav", "root": "C4", "gain": 0.8}
    ]},
    {"name": "Monsters", "kit": {
      "36": "samples/bite.wav",
      "38": {"file": "claw.json", "tune": -2, "source": "me", "license": "own work"}
    }}
  ]
}
```

- A bare name copies that preset, from `"soundfont"` (default `GeneralUser-GS.sf2`).
- `file` spreads one sound over all keys; `root` (default C4) plays it as recorded. With
  `samples`, each covers the keys nearest its root unless `low` and `high` say otherwise.
- `loop` holds a sound while the note lasts: start and end seconds, blended to hide the join.
- `kit` plays one sound per key to its end. Long ones fade by about 1 dB per second.
- `bank` and `program` are optional; new instruments take the first free ones.

Put the .sf2 in a `soundfonts` folder and name it in a music recipe: `"soundfont": "my.sf2"`.
Drum tracks choose a kit with `"drum": 36, "kit": "Monsters"`.

Licences come from the `credits.json` that `sfx import` writes, or `source`, `author` and
`license` in the recipe. They are listed inside the font and in `my-LICENSE.txt`: read its
warnings, and send it along when you share the font.

`sfx help` lists the commands, `sfx fields` every setting. `impact` in a recipe is
the moment the action lands: start the sound that many seconds before the hit frame.
The same recipe, style, samples and tool version give the same audio.

Free to use, and your audio is yours. The software itself may not be sold: see [LICENSE](LICENSE).
