---
layout: home
hero:
  name: sfx-studio
  text: Game sound from small recipes
  tagline: Make sound effects and looping music from JSON files that you or an AI agent can edit.
  image:
    src: /logo.svg
    alt: sfx-studio logo
  actions:
    - theme: brand
      text: Get started
      link: /getting-started
    - theme: alt
      text: Guide for AI agents
      link: /agents
features:
  - title: Built for games
    details: Every sound knows the moment its action lands, and one recipe exports many variations.
  - title: Always editable
    details: A recipe is plain text. Change it from the command line or the editor, and get the same audio every time.
  - title: Mix in real sounds
    details: Layer recordings and SoundFonts with generated sound, then export OGG, MP3 or WAV.
---

## Listen

Generated entirely by the tool, from the recipes in `examples/vampire`:

<div class="sounds">
<p>Claw hit <audio controls preload="none" src="./audio/claw-hit.ogg"></audio></p>
<p>Claw scratch <audio controls preload="none" src="./audio/claw-scratch.ogg"></audio></p>
<p>Bat dash <audio controls preload="none" src="./audio/bat-dash.ogg"></audio></p>
<p>Blood pickup <audio controls preload="none" src="./audio/blood-pickup.ogg"></audio></p>
<p>Enemy death <audio controls preload="none" src="./audio/enemy-death.ogg"></audio></p>
</div>

<style>
.sounds p { display: flex; align-items: center; justify-content: space-between; gap: 16px; flex-wrap: wrap; max-width: 520px; }
</style>
