# The editor

```sh
sfx ui my-sounds
```

This opens a page in your browser with every recipe in the folder. Press Ctrl+C in the terminal to stop it.

- **Sounds:** drag layers along the timeline, move the sliders and pick a take.
- **Music:** change notes on a grid, track by track and section by section.
- **Player:** the bar at the bottom plays, seeks and repeats. Music starts after its first part is ready, while the rest is still being made.
- **Save, Save as, Export:** these write the same files as the commands.

If a file changed on disk while you were editing, it asks before replacing it, so you and an AI agent can work on the same folder.

Only your computer can reach the page, and only files in the opened folder can be written. Use `--port 8080` for a fixed port and `--no-open` to stop the browser opening.
