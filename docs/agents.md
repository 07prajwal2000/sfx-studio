# For AI agents

An agent can make sounds from the command line without hearing them.

## Install the skill

A skill loads by itself when you ask for game audio. With [Node.js](https://nodejs.org) installed, run this in your game's folder:

```sh
npx skills add 07prajwal2000/sfx-studio
```

It works with Claude Code, Cursor, Codex and other agents that support skills. Add `-g` to install it for all your projects. To do it by hand, copy `skills/sfx-studio` from the Windows zip or the repo into your agent's skills folder, such as `.claude/skills`.

The agent also needs [`sfx` and ffmpeg](./getting-started) on your PATH.

## Or paste a prompt

For any other agent:

````md
Use the `sfx` command to make game audio. Add --json to any command for structured output.

1. Run `sfx fields` once to learn the recipe fields and their ranges.
2. Start from the closest action: `sfx new hit --material flesh -o hit.json --style style.json`
3. To use recorded sounds, read the first part of the `-README.md` beside the .sf2, then
   search it for words such as `bite` or `whoosh`. Use a sound as a layer:
   `sfx set hit.json layers.body.source=sample "layers.body.file=FONT.sf2#KIT:KEY"`
4. Check each change: `sfx inspect hit.json --png hit.png`, then look at the image.
   Check takes 2 and 3 too with `--take 2`.
5. Export variations: `sfx export hit.json --takes 5`
6. Say what you measured. Ask the user to listen: only they can judge how it sounds.
````

## Reading the measurements

| `sfx inspect` shows | What to look for |
|---|---|
| `clipped_samples` | should be 0 |
| `peak_at_s` | close to `impact_s` for hits, or the sound feels late |
| `loudest_50ms_db` | compare effects: a finisher should be louder than a light hit |
| `brightness_hz` | a small light sound is higher than a big heavy one |
| `low_under_250hz` | near 90 percent sounds boomy and is lost on small speakers |

## Tips

- Two to four strong layers beat ten weak ones.
- Put a short bright layer at the impact and the body just after it.
- Shift the pitch of a recording and add a generated layer, so it no longer sounds like the original.
- Set the `impact` time first, then place layers around it with `at`.
