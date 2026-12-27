# Sound effects

A recipe describes one action. Start from one with `sfx new`: `claw`, `dash`, `death`, `hit`, `pickup`, `step` or `ui`.

```sh
sfx new claw --material flesh --weight 0.5 --force 0.6 -o claw.json
```

## The whole sound

| Field | What it does |
|---|---|
| `material` | bone, flesh, glass, metal, stone or wood |
| `weight` | 0 light and small, 1 heavy: lower and longer |
| `force` | 0 gentle, 1 violent: brighter and grittier |
| `vary` | how much takes 2, 3 and so on differ from take 1 |
| `impact` | seconds into the file where the action lands |
| `room` | amount of the game's shared echo |
| `seed` | another number gives another random version |

Start the sound `impact` seconds before the hit frame of your animation.

`style.json` holds the key, brightness and room that all sounds of one game share.

## Layers

A sound is a stack of layers. Each has a `source`:

| Source | Good for |
|---|---|
| `noise` | whooshes, scrapes, breath, cracks |
| `tone` | thumps, growls, magic |
| `modal` | struck objects: metal, bone, stone |
| `pluck` | strings and bright pickups |
| `grains` | cloth, gravel, debris |
| `bubbles` | liquids and blood |
| `sample` | your own recording, or one from a SoundFont |

`at` places a layer in seconds from the impact; negative is before it. `gain` sets its level.

```sh
sfx set claw.json layers.growl.gain=0.7          # change one value
sfx set claw.json layers.spark.source=noise layers.spark.cutoff=6000   # add a layer
sfx set claw.json layers.spark=null              # delete it
sfx set claw.json material=stone -o claw-wall.json   # save as another sound
```

## Your own recordings

```sh
sfx import bite.mp3 --source "https://example.com/bite" --license CC0
sfx set claw.json layers.bite.source=sample layers.bite.file=samples/bite.wav layers.bite.pitch=-4
```

`import` copies the sound into `samples/` and notes where it came from. Trim it with `start` and `end`, or play it backwards with `reverse=true`. [SoundFonts](./soundfonts) hold hundreds of sounds in one file.

All fields and their ranges are in [Recipe fields](./fields).
