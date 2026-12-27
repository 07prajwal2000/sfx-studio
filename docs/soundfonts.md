# SoundFonts

A SoundFont (`.sf2`) is one file that holds instruments and kits. You can build your own from recordings, sound recipes and parts of other fonts, then use it for both effects and music.

## Build one

```json
{
  "version": 1,
  "kind": "font",
  "name": "My Game",
  "instruments": [
    "Pipe Organ",
    { "name": "Ghost Choir", "file": "samples/moan.wav", "root": "A3", "loop": [0.6, 1.8] },
    { "name": "Monsters", "kit": {
      "36": "samples/bite.wav",
      "37": "samples/growl.wav"
    } }
  ]
}
```

```sh
sfx font my-font.json -o soundfonts/my.sf2
```

- A bare name copies that instrument from `GeneralUser-GS.sf2`, or the font named in `"soundfont"`.
- `file` spreads one sound over the keyboard. `root` is the key that plays it as recorded.
- `kit` gives each key its own sound. Keys go from 1 to 127.

It writes three files: the font, `my-LICENSE.txt` with the source and licence of each sound, and `my-README.md`.

## The README of a font

A font cannot be read like text, so the README lists every instrument and kit sound with its key, length, loudest moment and tone. People and [AI agents](./agents) use it to choose sounds. You can write one for any font:

```sh
sfx instruments --soundfont soundfonts/GeneralUser-GS.sf2 -o soundfonts/GeneralUser-GS-README.md
```

## Use it in an effect

Write the font, the kit and the key as the `file` of a sample layer:

```sh
sfx set hit.json layers.body.source=sample "layers.body.file=my.sf2#Monsters:36"
```

With a range such as `#Monsters:36-40`, every take uses the next key.

## Use it in music

Set `"soundfont": "my.sf2"` in the music recipe. Tracks name an `instrument`, or a kit sound with `"drum": 36, "kit": "Monsters"`.

The tool looks for fonts beside the recipe, then in a `soundfonts` folder where you run it or beside `sfx.exe`.

## Sharing

Sounds keep the licence they came with. Read `my-LICENSE.txt` and its warnings before you give a font to others.
