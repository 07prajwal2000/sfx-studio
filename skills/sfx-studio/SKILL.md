---
name: sfx-studio
description: Make, edit, mix and export game sound effects and looping game music with the sfx command-line tool. Use when the user wants a sound for a game action (hit, slash, dash, jump, footstep, pickup, death, UI click), battle or background music, variations of a sound, a mix of recordings, or a custom SoundFont (.sf2).
---

# sfx-studio

`sfx` turns small JSON recipes into game audio. You cannot hear the result, so measure it and let the user judge it.

If `sfx help` fails, the tool is missing: point the user to https://07prajwal2000.github.io/sfx-studio/getting-started. OGG, MP3 and recordings also need `ffmpeg` on PATH.

## Workflow

1. Run `sfx help`, and `sfx fields` for every recipe field and its range. Do not guess field names.
2. Look for an existing `style.json` and recipes, and match them. For a new game run `sfx init`.
3. Start from the closest action:
   `sfx new hit --material flesh -o hit.json --style style.json`
4. Edit with `sfx set`. Add `-o other.json` to keep the original.
   `sfx set hit.json force=0.8 layers.thump.decay=0.2`
5. Measure takes 1, 2 and 3, and look at the image:
   `sfx inspect hit.json --take 2 --json --png hit.png`
6. Export variations: `sfx export hit.json --takes 5 -o out/hit.ogg`
7. Tell the user what you made, where it is and its `impact` time, and ask them to listen. Never claim it sounds good.

Add `--json` to any command for structured output.

## Designing a sound

- Think about what physically happens: a claw is several fast scrapes on cloth and skin, not a drum.
- Use two to four strong layers: a short bright one at the impact, the body just after it, and a quieter tail.
- `at` is in seconds from the impact; negative starts before it. The game starts the file `impact` seconds before the hit frame.
- For a combo, make each step longer, louder and deeper than the one before.
- Shift, trim, reverse or filter recordings and add generated layers, so the result is new.

## Using recordings and SoundFonts

- One recording: `sfx import bite.mp3 --source URL --license CC0`, then use it as a `sample` layer.
- A SoundFont has a `-README.md` beside it that lists each kit sound with its key, length, loudest moment and tone. Read the first part, then search it for words such as `bite` or `whoosh`; it can have thousands of lines.
- If the README is missing: `sfx instruments --soundfont my.sf2 -o my-README.md`
- Use a kit sound as a layer. A key range gives each take another sound:
  `sfx set hit.json layers.body.source=sample "layers.body.file=my.sf2#Monsters:36-40"`
- To land a sound on the impact, set `at` to minus its "Loudest at" time.
- Build a font with `sfx font my-font.json -o my.sf2`. Format: https://07prajwal2000.github.io/sfx-studio/soundfonts

## Reading `sfx inspect`

| Problem | Sign | Try |
|---|---|---|
| Distorted | `clipped_samples` above 0 | lower `peak_db` or `drive` |
| Feels late or early | `peak_at_s` far from `impact_s` on a hit | move layers with `at`, trim with `start`, shorten `attack` |
| Boomy | `low_under_250hz` near 70 or more | `filter=high` with a `cutoff` near 170 on the body |
| Voice drowns the hit | the peak falls on the growl or yell | lower its `gain`, or start it later |
| One take is odd | its numbers differ a lot from the others | remove that key from the range, or lower `vary` |

## Music

- `sfx new battle -o siege.json` starts a looping piece. It needs a SoundFont in a `soundfonts` folder.
- Edit `order`, `sections` and `tracks`. `sfx help` explains the pattern notation.
- Check the join with `sfx export siege.json --loops 2`. Use `--stems` for parts a game can fade, and OGG for loops.
- If the tool reports a different SoundFont, ask the user before setting `soundfont_sha256`: the music may change.

`sfx ui` opens the same recipes in a browser, for users who prefer to edit by hand.
