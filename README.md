<p align="center"><img src="docs/public/logo.svg" width="112" alt=""></p>
<h1 align="center">sfx-studio</h1>
<p align="center">Make game sound effects and looping music from small JSON recipes, by hand or with an AI agent.</p>
<p align="center">
  <a href="https://07prajwal2000.github.io/sfx-studio/">Docs</a> ·
  <a href="https://github.com/07prajwal2000/sfx-studio/releases">Download for Windows</a> ·
  <a href="https://07prajwal2000.github.io/sfx-studio/agents">Guide for AI agents</a>
</p>

- **One recipe, many takes:** export variations so a hit never sounds the same twice.
- **Editable everywhere:** change a recipe from the command line or in a local browser editor. The same recipe gives the same audio.
- **Real sounds too:** layer your recordings and SoundFonts with generated sound.
- **Music that loops:** with synced stems a game can fade in and out.

## Quick start

Install [ffmpeg](https://ffmpeg.org/download.html), then download `sfx.exe` or build it with `go build -o sfx.exe .`

```sh
sfx init                                      # one style.json per game
sfx new claw --material flesh -o claw.json    # describe the action
sfx set claw.json force=0.8 layers.growl.gain=0.7
sfx inspect claw.json --png claw.png          # measure it, for agents that cannot listen
sfx export claw.json --takes 5                # claw-01.ogg to claw-05.ogg
sfx ui                                        # or edit in the browser
```

## Use it with an AI agent

```sh
npx skills add 07prajwal2000/sfx-studio
```

This teaches Claude Code, Cursor, Codex and other agents to use `sfx`.

## Learn more

- [Sound effects](https://07prajwal2000.github.io/sfx-studio/sound-effects)
- [Music](https://07prajwal2000.github.io/sfx-studio/music)
- [Your own SoundFonts](https://07prajwal2000.github.io/sfx-studio/soundfonts)
- [The editor](https://07prajwal2000.github.io/sfx-studio/editor)
- [Commands](https://07prajwal2000.github.io/sfx-studio/commands) and [recipe fields](https://07prajwal2000.github.io/sfx-studio/fields)

Example recipes are in [`examples/vampire`](examples/vampire).

## Licence

Free to use, and your audio is yours, including in games you sell. The software itself may not be sold. See [LICENSE](LICENSE).
