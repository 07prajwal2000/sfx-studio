# Commands

This is the output of `sfx help`.

```text
sfx: game sounds from editable JSON recipes

  sfx init                          write style.json, the look-and-feel shared by one game's sounds
  sfx new <action> [-o hit.json]    start a recipe: battle, claw, dash, death, hit, pickup, step, ui
      --material M --weight 0-1 --force 0-1 --seed N --style style.json --force-overwrite
  sfx set <recipe> path=value...    edit in place, e.g. material=stone layers.thump.decay=0.3
      -o other.json                 save as another file instead
      layers.NAME=null deletes a layer; setting layers.NAME.source creates one
  sfx render <recipe> [-o x.wav]    make a WAV
  sfx export <recipe> [-o x.ogg]    make an OGG (or .mp3, .wav)
      --takes N                     N variations: x-01.ogg, x-02.ogg, ...
      --mono                        one channel, for sounds the game positions itself
      --stems                       music: also one synced file per stem, for combat fades
      --loops N                     music: repeat N times, to hear the loop point
  sfx instruments                   every instrument in the SoundFont, for music tracks
      --soundfont my.sf2            look in another font
      -o my-README.md               write a guide to it: every kit sound, its length and tone
  sfx font <font.json> [-o my.sf2]  build a small SoundFont from other fonts, recordings and recipes
  sfx inspect <recipe|audio>        loudness, clipping, attack, brightness
      --png x.png --take N          also draw a spectrogram; pick the variation
  sfx import <audio>                copy a recording into samples/ for "sample" layers
      --source URL --author NAME --license CC0 --dir samples
  sfx ui [folder]                   edit the recipes in a folder on a local web page
      --port N --no-open            fixed port; do not open the browser
  sfx fields                        every recipe field, its range and meaning

Music patterns: bars split by |, equal steps by spaces. . rest, - hold, 1-15 scale degree
above the chord root, c chord, D4 exact note, x hit; ^ _ octave, ! accent, ? ghost, 1,5 stack.

Every command accepts --json. Materials: bone, flesh, glass, metal, stone, wood
```
