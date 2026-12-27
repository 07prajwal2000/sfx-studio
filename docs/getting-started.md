# Getting started

## Install on Windows

1. Download the zip from the [releases page](https://github.com/07prajwal2000/sfx-studio/releases) and unzip it.
2. Put `sfx.exe` in a folder on your PATH.
3. Install [ffmpeg](https://ffmpeg.org/download.html) and put it on your PATH too. It writes OGG and MP3 and reads recordings.

## Or build it

With [Go](https://go.dev/dl/) installed:

```sh
git clone https://github.com/07prajwal2000/sfx-studio
cd sfx-studio
go build -o sfx.exe .
```

Releases are built for Windows only.

## Your first sound

```sh
sfx init                                 # style.json: the look and feel of one game
sfx new hit --material flesh -o hit.json --style style.json
sfx set hit.json force=0.8               # more violent
sfx export hit.json --takes 5            # hit-01.ogg to hit-05.ogg
```

Prefer to see it? `sfx ui` opens [the editor](./editor) on the current folder.

## Your first music

Instruments come from a SoundFont, which you download once (32 MB):

```sh
mkdir soundfonts
curl -L -o soundfonts/GeneralUser-GS.sf2 https://raw.githubusercontent.com/mrbumpy409/GeneralUser-GS/684543d5e5efaef08d02be50dcda8d552478fa60/GeneralUser-GS.sf2
sfx new battle -o battle.json
sfx export battle.json
```
