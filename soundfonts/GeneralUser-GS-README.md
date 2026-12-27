<!-- written by sfx-studio -->
# GeneralUser-GS.sf2

287 instruments and kits, 795 kit sounds. Written by `sfx instruments --soundfont GeneralUser-GS.sf2 -o GeneralUser-GS-README.md`.

Large file? Read this first part, then search it for a word such as `bite`, `door` or `whoosh`.

## How to use it

Keep the .sf2 beside your recipe or in a `soundfonts` folder.

One kit sound as a layer of a sound recipe:

```
sfx set hit.json layers.body.source=sample "layers.body.file=GeneralUser-GS.sf2#Standard 1:27"
```

- End with a key range, such as `:36-40`, and each take of `sfx export --takes` uses the next key.
- Shape it with `start`, `end`, `pitch`, `attack`, `decay`, `reverse`, `filter` and `gain`: see `sfx fields`.
- `at` is in seconds from the impact. To land a sound on it, use minus its "Loudest at" time.
- Mix two to four sounds with generated layers (noise, tone, grains), then check with `sfx inspect`.
- In music, a drum track plays a key: `"drum": 27, "kit": "Standard 1"`.

In music, set `"soundfont": "GeneralUser-GS.sf2"` and name an instrument in a track: `"instrument": "..."`.

## Instruments

Key 60 is middle C (C4).

| Name | Bank:program | Keys |
|---|---|---|
| Grand Piano | 0:0 | 0-127 |
| Bright Grand Piano | 0:1 | 0-127 |
| Electric Grand Piano | 0:2 | 0-127 |
| Honky-Tonk Piano | 0:3 | 0-127 |
| Tine Electric Piano | 0:4 | 0-120 |
| FM Electric Piano | 0:5 | 0-127 |
| Harpsichord | 0:6 | 0-117 |
| Clavinet | 0:7 | 0-115 |
| Celeste | 0:8 | 0-127 |
| Glockenspiel | 0:9 | 0-127 |
| Music Box | 0:10 | 0-125 |
| Vibraphone | 0:11 | 0-114 |
| Marimba | 0:12 | 0-127 |
| Xylophone | 0:13 | 21-127 |
| Tubular Bells | 0:14 | 0-127 |
| Dulcimer | 0:15 | 0-112 |
| Tonewheel Organ | 0:16 | 0-115 |
| Percussive Organ | 0:17 | 0-124 |
| Rock Organ | 0:18 | 0-124 |
| Pipe Organ | 0:19 | 0-127 |
| Reed Organ | 0:20 | 0-115 |
| Accordion | 0:21 | 0-117 |
| Harmonica | 0:22 | 0-117 |
| Bandoneon | 0:23 | 0-120 |
| Nylon Guitar | 0:24 | 0-108 |
| Steel Guitar | 0:25 | 0-108 |
| Jazz Guitar | 0:26 | 0-113 |
| Clean Guitar | 0:27 | 0-109 |
| Muted Guitar | 0:28 | 0-118 |
| Overdrive Guitar | 0:29 | 0-122 |
| Distortion Guitar | 0:30 | 0-112 |
| Guitar Harmonics | 0:31 | 0-127 |
| Acoustic Bass | 0:32 | 0-108 |
| Finger Bass | 0:33 | 0-127 |
| Pick Bass | 0:34 | 0-127 |
| Fretless Bass | 0:35 | 0-127 |
| Slap Bass 1 | 0:36 | 0-127 |
| Slap Bass 2 | 0:37 | 0-127 |
| Synth Bass 1 | 0:38 | 0-127 |
| Synth Bass 2 | 0:39 | 0-108 |
| Violin | 0:40 | 0-112 |
| Viola | 0:41 | 0-127 |
| Cello | 0:42 | 0-108 |
| Double Bass | 0:43 | 0-108 |
| Tremolo Strings | 0:44 | 0-110 |
| Pizzicato Strings | 0:45 | 0-112 |
| Orchestral Harp | 0:46 | 0-116 |
| Timpani | 0:47 | 0-108 |
| Fast Strings | 0:48 | 0-110 |
| Slow Strings | 0:49 | 0-110 |
| Synth Strings 1 | 0:50 | 0-113 |
| Synth Strings 2 | 0:51 | 0-116 |
| Concert Choir | 0:52 | 0-115 |
| Voice Oohs | 0:53 | 0-127 |
| Synth Voice | 0:54 | 0-115 |
| Orchestra Hit | 0:55 | 0-108 |
| Trumpet | 0:56 | 0-127 |
| Trombone | 0:57 | 0-108 |
| Tuba | 0:58 | 0-127 |
| Muted Trumpet | 0:59 | 0-127 |
| French Horns | 0:60 | 0-108 |
| Brass Section | 0:61 | 0-108 |
| Synth Brass 1 | 0:62 | 0-127 |
| Synth Brass 2 | 0:63 | 0-127 |
| Soprano Sax | 0:64 | 0-120 |
| Alto Sax | 0:65 | 0-110 |
| Tenor Sax | 0:66 | 0-120 |
| Baritone Sax | 0:67 | 0-108 |
| Oboe | 0:68 | 0-117 |
| English Horn | 0:69 | 0-112 |
| Bassoon | 0:70 | 0-117 |
| Clarinet | 0:71 | 0-123 |
| Piccolo | 0:72 | 0-127 |
| Flute | 0:73 | 0-123 |
| Recorder | 0:74 | 0-108 |
| Pan Flute | 0:75 | 0-111 |
| Bottle Blow | 0:76 | 0-127 |
| Shakuhachi | 0:77 | 0-127 |
| Whistle | 0:78 | 0-127 |
| Ocarina | 0:79 | 0-127 |
| Square Lead | 0:80 | 0-127 |
| Saw Lead | 0:81 | 0-127 |
| Synth Calliope | 0:82 | 0-127 |
| Chiffer Lead | 0:83 | 0-113 |
| Charang | 0:84 | 0-115 |
| Solo Vox | 0:85 | 0-127 |
| 5th Saw Wave | 0:86 | 0-127 |
| Bass & Lead | 0:87 | 0-127 |
| Fantasia | 0:88 | 0-108 |
| Warm Pad | 0:89 | 0-110 |
| Polysynth | 0:90 | 0-108 |
| Space Voice | 0:91 | 0-127 |
| Bowed Glass | 0:92 | 0-111 |
| Metal Pad | 0:93 | 0-127 |
| Halo Pad | 0:94 | 0-115 |
| Sweep Pad | 0:95 | 0-108 |
| Ice Rain | 0:96 | 0-127 |
| Soundtrack | 0:97 | 0-108 |
| Crystal | 0:98 | 0-127 |
| Atmosphere | 0:99 | 0-127 |
| Brightness | 0:100 | 0-127 |
| Goblin | 0:101 | 0-108 |
| Echo Drops | 0:102 | 0-127 |
| Star Theme | 0:103 | 0-127 |
| Sitar | 0:104 | 12-108 |
| Banjo | 0:105 | 0-108 |
| Shamisen | 0:106 | 0-127 |
| Koto | 0:107 | 0-108 |
| Kalimba | 0:108 | 0-127 |
| Bagpipes | 0:109 | 0-108 |
| Fiddle | 0:110 | 0-112 |
| Shenai | 0:111 | 0-127 |
| Tinker Bell | 0:112 | 0-127 |
| Agogo | 0:113 | 0-127 |
| Steel Drums | 0:114 | 0-120 |
| Wood Block | 0:115 | 0-127 |
| Taiko Drum | 0:116 | 0-108 |
| Melodic Tom | 0:117 | 0-127 |
| Synth Drum | 0:118 | 0-127 |
| Reverse Cymbal | 0:119 | 0-127 |
| Fret Noise | 0:120 | 0-108 |
| Breath Noise | 0:121 | 0-108 |
| Seashore | 0:122 | 0-108 |
| Birds | 0:123 | 0-127 |
| Telephone 1 | 0:124 | 0-127 |
| Helicopter | 0:125 | 0-108 |
| Applause | 0:126 | 0-108 |
| Gun Shot | 0:127 | 0-127 |
| Synth Bass 101 | 1:38 | 0-127 |
| Tremolo Strings Mono | 1:44 | 0-110 |
| Fast Strings Mono | 1:48 | 0-110 |
| Slow Strings Mono | 1:49 | 0-110 |
| Concert Choir Mono | 1:52 | 0-115 |
| Trumpet 2 | 1:56 | 0-127 |
| Trombone 2 | 1:57 | 0-108 |
| Solo French Horn | 1:60 | 0-108 |
| Brass Section Mono | 1:61 | 0-108 |
| Square Wave | 1:80 | 0-127 |
| Saw Wave | 1:81 | 0-127 |
| Synth Mallet | 1:98 | 0-109 |
| Cut Noise | 1:120 | 0-127 |
| Fl. Key Click | 1:121 | 0-127 |
| Rain | 1:122 | 0-127 |
| Dog | 1:123 | 0-127 |
| Telephone 2 | 1:124 | 0-127 |
| Car-Engine | 1:125 | 0-127 |
| Laughing | 1:126 | 0-127 |
| Machine Gun | 1:127 | 0-127 |
| Echo Pan | 2:102 | 0-127 |
| String Slap | 2:120 | 0-127 |
| Thunder | 2:122 | 0-127 |
| Horse Gallop | 2:123 | 0-127 |
| Door Creaking | 2:124 | 0-127 |
| Car-Stop | 2:125 | 0-127 |
| Scream | 2:126 | 0-127 |
| Lasergun | 2:127 | 0-127 |
| Wind | 3:122 | 0-127 |
| Bird 2 | 3:123 | 0-127 |
| Door | 3:124 | 0-127 |
| Car-Pass | 3:125 | 0-127 |
| Punch | 3:126 | 0-127 |
| Explosion | 3:127 | 0-127 |
| Stream | 4:122 | 0-127 |
| Scratch | 4:124 | 0-127 |
| Car-Crash | 4:125 | 0-127 |
| Heart Beat | 4:126 | 0-127 |
| Bubbles | 5:122 | 0-127 |
| Windchime | 5:124 | 0-127 |
| Siren | 5:125 | 0-127 |
| Footsteps | 5:126 | 0-127 |
| Train | 6:125 | 0-127 |
| Jet Plane | 7:125 | 0-127 |
| Chorused Tine EP | 8:4 | 0-120 |
| Chorused FM EP | 8:5 | 0-127 |
| Coupled Harpsichord | 8:6 | 0-108 |
| Church Bells | 8:14 | 0-127 |
| Detuned Tnwl. Organ | 8:16 | 0-115 |
| Detuned Perc. Organ | 8:17 | 0-124 |
| Pipe Organ 2 | 8:19 | 0-127 |
| Italian Accordion | 8:21 | 0-120 |
| Ukulele | 8:24 | 0-127 |
| 12-String Guitar | 8:25 | 0-108 |
| Hawaiian Guitar | 8:26 | 0-109 |
| Chorused Clean Gt. | 8:27 | 0-109 |
| Funk Guitar | 8:28 | 0-127 |
| Feedback Guitar | 8:30 | 0-127 |
| Guitar Feedback | 8:31 | 0-127 |
| Acid Bass | 8:38 | 0-127 |
| Beef FM Bass | 8:39 | 0-108 |
| Orchestra Pad | 8:48 | 0-110 |
| Synth Strings 3 | 8:50 | 0-113 |
| Brass Section 2 | 8:61 | 0-127 |
| Synth Brass 3 | 8:62 | 12-108 |
| Synth Brass 4 | 8:63 | 0-108 |
| Sine Wave | 8:80 | 0-127 |
| Doctor Solo | 8:81 | 0-127 |
| Taisho Koto | 8:107 | 0-108 |
| Castanets | 8:115 | 0-127 |
| Concert Bass Drum | 8:116 | 0-127 |
| Melodic Tom 2 | 8:117 | 0-127 |
| 808 Tom | 8:118 | 0-127 |
| Starship | 8:125 | 0-127 |
| Carillon | 9:14 | 0-127 |
| Burst Noise | 9:125 | 0-127 |
| Piano & Str.-Fade | 11:0 | 0-127 |
| Piano & Str.-Sus | 11:1 | 0-127 |
| Tine & FM EPs | 11:4 | 0-127 |
| Piano & FM EP | 11:5 | 0-127 |
| Harpsichord noVel | 11:6 | 0-117 |
| Tinkling Bells | 11:8 | 0-114 |
| Vibraphone No Trem. | 11:11 | 0-114 |
| Bell Tower | 11:14 | 0-127 |
| Tonewheel Org noVel | 11:16 | 0-115 |
| Percussive Org noVel | 11:17 | 0-124 |
| Rock Organ noVel | 11:18 | 0-124 |
| Pipe Organ noVel | 11:19 | 0-127 |
| Reed Organ noVel | 11:20 | 0-115 |
| Wah Guitar (CC21) | 11:29 | 0-122 |
| Techno Bass | 11:38 | 0-127 |
| Pulse Bass | 11:39 | 0-127 |
| Velo Strings | 11:49 | 0-110 |
| Synth Strings 4 | 11:50 | 0-108 |
| Synth Strings 5 | 11:51 | 0-108 |
| Brass Section 3 | 11:61 | 0-127 |
| Whistlin' | 11:78 | 0-127 |
| Sawtooth Stab | 11:81 | 0-127 |
| Harpsi Pad | 11:88 | 0-108 |
| Solar Wind | 11:89 | 0-108 |
| Mystery Pad | 11:96 | 0-108 |
| Synth Chime | 11:98 | 0-108 |
| Bright Saw Stack | 11:100 | 0-108 |
| Cymbal Crash | 11:119 | 0-127 |
| Filter Snap | 11:121 | 0-127 |
| Howling Winds | 11:122 | 0-127 |
| Interference | 11:127 | 0-127 |
| Bell Piano | 12:0 | 0-127 |
| Bell Tine EP | 12:4 | 0-127 |
| Coupled Harpsi noVel | 12:6 | 0-108 |
| Christmas Bells | 12:10 | 0-108 |
| Detun Tnwl Org noVel | 12:16 | 0-115 |
| Detun Perc Org noVel | 12:17 | 0-124 |
| Pipe Organ 2 noVel | 12:19 | 0-127 |
| Clean Guitar 2 | 12:27 | 0-109 |
| Mean Saw Bass | 12:38 | 0-127 |
| Full Orchestra | 12:48 | 0-110 |
| Velo Strings Mono | 12:49 | 0-110 |
| Square Lead 2 | 12:80 | 0-127 |
| Saw Lead 2 | 12:81 | 0-127 |
| Fantasia 2 | 12:88 | 0-96 |
| Solar Wind 2 | 12:89 | 0-108 |
| Tambourine | 12:119 | 0-127 |
| White Noise Wave | 12:122 | 0-127 |
| Shooting Star | 12:127 | 0-127 |
| Woodwind Choir | 13:48 | 0-127 |
| Square Lead 3 | 13:80 | 0-127 |
| Saw Lead 3 | 13:81 | 0-127 |
| Night Vision | 13:88 | 0-113 |
| Mandolin | 16:25 | 0-127 |
| Tin Whistle | 24:75 | 0-127 |
| Tin Whistle Nm | 25:75 | 0-127 |
| Tin Whistle Or | 26:75 | 0-127 |
| Standard 1 Kit | 120:0 | 27-87 |
| Standard 2 Kit | 120:1 | 27-87 |
| Standard 3 Kit | 120:2 | 27-87 |
| Room Kit | 120:8 | 27-87 |
| Power Kit | 120:16 | 27-87 |
| Electronic Kit | 120:24 | 21-87 |
| 808/909 Kit | 120:25 | 21-87 |
| Dance Kit | 120:26 | 21-87 |
| Jazz Kit | 120:32 | 24-87 |
| Brush Kit | 120:40 | 27-87 |
| Orchestral Kit | 120:48 | 27-88 |
| SFX Kit | 120:56 | 39-84 |
| CM-64/32L Kit | 120:127 | 35-108 |

## Kits

| Kit | Keys | Sounds |
|---|---|---|
| Standard 1 | 27-87 | 61 |
| Standard 2 | 27-87 | 61 |
| Standard 3 | 27-87 | 61 |
| Room | 27-87 | 61 |
| Power | 27-87 | 61 |
| Electronic | 21-87 | 64 |
| 808/909 | 21-87 | 64 |
| Dance | 21-87 | 64 |
| Jazz | 24-87 | 62 |
| Brush | 27-87 | 61 |
| Orchestral | 27-88 | 62 |
| SFX | 39-84 | 46 |
| CM-64/32L | 35-108 | 67 |

## Kit sounds

Times are in seconds. Tone is measured brightness, in Hz: deep, low, mid, bright or very bright.
Names come from the original files.

### Standard 1

| Key | Sound | Length | Loudest at | Tone |
|---|---|---|---|---|
| 27 | Filter Snap | 0.11 | 0.01 | low, 633 |
| 28 | Slap | 0.26 | 0.02 | bright, 3296 |
| 29 | Scratch Push | 0.18 | 0.10 | mid, 1404 |
| 30 | Scratch Pull | 0.23 | 0.06 | mid, 1781 |
| 31 | Sticks | 0.20 | 0.01 | very bright, 5051 |
| 32 | Square Click | 0.00 | 0.00 | low, 783 |
| 33 | TR-808 Click | 0.03 | 0.00 | mid, 1446 |
| 34 | TR-808 Click | 3.10 | 0.00 | very bright, 5091 |
| 35 | Standard Kick 2 | 0.18 | 0.04 | deep, 105 |
| 36 | Standard Kick 3 | 0.14 | 0.01 | deep, 89 |
| 37 | Jazz Rim Shot | 0.17 | 0.00 | mid, 1534 |
| 38 | Standard Snare 1_v1 | 0.73 | 0.00 | deep, 397 |
| 39 | Hand Clap | 0.25 | 0.01 | mid, 2041 |
| 40 | Standard Snare 3 | 0.57 | 0.01 | mid, 1309 |
| 41 | Standard Tom 5 | 16.61 | 0.01 | deep, 164 |
| 42 | Hi-Hat Closed Hard | 0.20 | 0.01 | very bright, 10394 |
| 43 | Standard Tom 5 | 14.80 | 0.00 | deep, 183 |
| 44 | Hi-Hat Pedal | 0.10 | 0.02 | very bright, 9443 |
| 45 | Standard Tom 4 | 12.79 | 0.00 | deep, 138 |
| 46 | Hi-Hat Open | 10.63 | 0.02 | very bright, 6940 |
| 47 | Standard Tom 3 | 10.67 | 0.01 | deep, 156 |
| 48 | Standard Tom 2 | 9.03 | 0.00 | deep, 193 |
| 49 | Crash Cymbal | 3.98 | 0.06 | bright, 4873 |
| 50 | Standard Tom 1 | 6.80 | 0.00 | deep, 257 |
| 51 | Ride Cymbal | 4.15 | 0.00 | mid, 2453 |
| 52 | Chinese Cymbal | 3.65 | 0.03 | mid, 2133 |
| 53 | Ride Bell | 2.80 | 0.02 | bright, 3558 |
| 54 | Tambourine | 0.99 | 0.01 | very bright, 8078 |
| 55 | Splash Cymbal | 1.76 | 0.07 | very bright, 5756 |
| 56 | Cowbell | 0.17 | 0.00 | mid, 1502 |
| 57 | Crash Cymbal | 3.35 | 0.05 | very bright, 5766 |
| 58 | Vibra Slap | 1.20 | 0.11 | bright, 4286 |
| 59 | Ride Cymbal | 3.92 | 0.00 | bright, 2574 |
| 60 | Bongo Rim | 0.12 | 0.01 | mid, 1209 |
| 61 | Bongo Tone | 0.13 | 0.00 | low, 408 |
| 62 | Conga High Muted | 0.08 | 0.01 | low, 740 |
| 63 | Conga High Open | 0.23 | 0.01 | deep, 304 |
| 64 | Tumba Low | 0.15 | 0.02 | deep, 267 |
| 65 | Timbale Rim | 0.35 | 0.01 | mid, 1855 |
| 66 | Timbale Low | 0.34 | 0.01 | mid, 1044 |
| 67 | Agogo | 0.11 | 0.00 | very bright, 6609 |
| 68 | Agogo | 0.14 | 0.00 | bright, 4984 |
| 69 | Cabasa | 0.09 | 0.03 | very bright, 6675 |
| 70 | Maracas | 0.18 | 0.03 | very bright, 11019 |
| 71 | Whistle Short | 0.09 | 0.07 | mid, 2468 |
| 72 | Whistle Long | 0.38 | 0.27 | mid, 2169 |
| 73 | Guiro Short | 0.05 | 0.01 | very bright, 5769 |
| 74 | Guiro Long | 0.30 | 0.24 | very bright, 5034 |
| 75 | Claves | 0.06 | 0.00 | mid, 2236 |
| 76 | Wood Block Med | 0.12 | 0.00 | mid, 1502 |
| 77 | Wood Block Med | 0.15 | 0.00 | mid, 1140 |
| 78 | Cuica Mute | 0.21 | 0.06 | low, 740 |
| 79 | Cuica Open | 0.29 | 0.04 | low, 499 |
| 80 | Triangle (Perc) | 0.06 | 0.01 | very bright, 7879 |
| 81 | Triangle (Perc) | 1.38 | 0.02 | very bright, 6842 |
| 82 | Shaker | 0.16 | 0.03 | very bright, 9484 |
| 83 | Jingle Bell | 0.44 | 0.07 | very bright, 6916 |
| 84 | Chimes | 17.75 | 0.71 | very bright, 7156 |
| 85 | Castanets | 0.04 | 0.00 | bright, 4753 |
| 86 | Surdo Muted | 0.21 | 0.01 | low, 594 |
| 87 | Surdo Open | 1.66 | 0.01 | deep, 137 |

### Standard 2

| Key | Sound | Length | Loudest at | Tone |
|---|---|---|---|---|
| 27 | Filter Snap | 0.11 | 0.01 | low, 633 |
| 28 | Slap | 0.26 | 0.02 | bright, 3296 |
| 29 | Scratch Push | 0.18 | 0.10 | mid, 1404 |
| 30 | Scratch Pull | 0.23 | 0.06 | mid, 1781 |
| 31 | Sticks | 0.20 | 0.01 | very bright, 5051 |
| 32 | Square Click | 0.00 | 0.00 | low, 783 |
| 33 | TR-808 Click | 0.03 | 0.00 | mid, 1446 |
| 34 | TR-808 Click | 3.10 | 0.00 | very bright, 5091 |
| 35 | Standard Kick 2 | 0.18 | 0.04 | deep, 105 |
| 36 | Standard Kick 1 | 0.27 | 0.02 | deep, 106 |
| 37 | Jazz Rim Shot | 0.13 | 0.01 | mid, 1940 |
| 38 | Standard Snare 4 | 0.48 | 0.01 | mid, 1361 |
| 39 | Hand Clap | 0.25 | 0.01 | mid, 2041 |
| 40 | Standard Snare 3 | 0.57 | 0.01 | mid, 1322 |
| 41 | Standard Tom 5 | 16.61 | 0.01 | deep, 164 |
| 42 | Hi-Hat Closed Hard | 0.20 | 0.01 | very bright, 10394 |
| 43 | Standard Tom 5 | 14.80 | 0.00 | deep, 183 |
| 44 | Hi-Hat Pedal | 0.10 | 0.02 | very bright, 9443 |
| 45 | Standard Tom 4 | 12.79 | 0.00 | deep, 138 |
| 46 | Hi-Hat Open | 10.63 | 0.02 | very bright, 6940 |
| 47 | Standard Tom 3 | 10.67 | 0.01 | deep, 156 |
| 48 | Standard Tom 2 | 9.03 | 0.00 | deep, 193 |
| 49 | Crash Cymbal | 3.98 | 0.06 | bright, 4873 |
| 50 | Standard Tom 1 | 6.80 | 0.00 | deep, 257 |
| 51 | Ride Cymbal | 4.15 | 0.00 | mid, 2453 |
| 52 | Chinese Cymbal | 3.65 | 0.03 | mid, 2133 |
| 53 | Ride Bell | 2.80 | 0.02 | bright, 3558 |
| 54 | Tambourine | 0.99 | 0.01 | very bright, 8078 |
| 55 | Splash Cymbal | 1.76 | 0.07 | very bright, 5756 |
| 56 | Cowbell | 0.17 | 0.00 | mid, 1502 |
| 57 | Crash Cymbal | 3.35 | 0.05 | very bright, 5766 |
| 58 | Vibra Slap | 1.20 | 0.11 | bright, 4286 |
| 59 | Ride Cymbal | 3.92 | 0.00 | bright, 2574 |
| 60 | Bongo Rim | 0.12 | 0.01 | mid, 1209 |
| 61 | Bongo Tone | 0.13 | 0.00 | low, 408 |
| 62 | Conga High Muted | 0.08 | 0.01 | low, 740 |
| 63 | Conga High Open | 0.23 | 0.01 | deep, 304 |
| 64 | Tumba Low | 0.15 | 0.02 | deep, 267 |
| 65 | Timbale Rim | 0.35 | 0.01 | mid, 1855 |
| 66 | Timbale Low | 0.34 | 0.01 | mid, 1044 |
| 67 | Agogo | 0.11 | 0.00 | very bright, 6609 |
| 68 | Agogo | 0.14 | 0.00 | bright, 4984 |
| 69 | Cabasa | 0.09 | 0.03 | very bright, 6675 |
| 70 | Maracas | 0.18 | 0.03 | very bright, 11019 |
| 71 | Whistle Short | 0.09 | 0.07 | mid, 2468 |
| 72 | Whistle Long | 0.38 | 0.27 | mid, 2169 |
| 73 | Guiro Short | 0.05 | 0.01 | very bright, 5769 |
| 74 | Guiro Long | 0.30 | 0.24 | very bright, 5034 |
| 75 | Claves | 0.06 | 0.00 | mid, 2236 |
| 76 | Wood Block Med | 0.12 | 0.00 | mid, 1502 |
| 77 | Wood Block Med | 0.15 | 0.00 | mid, 1140 |
| 78 | Cuica Mute | 0.21 | 0.06 | low, 740 |
| 79 | Cuica Open | 0.29 | 0.04 | low, 499 |
| 80 | Triangle (Perc) | 0.06 | 0.01 | very bright, 7879 |
| 81 | Triangle (Perc) | 1.38 | 0.02 | very bright, 6842 |
| 82 | Shaker | 0.16 | 0.03 | very bright, 9484 |
| 83 | Jingle Bell | 0.44 | 0.07 | very bright, 6916 |
| 84 | Chimes | 17.75 | 0.71 | very bright, 7156 |
| 85 | Castanets | 0.04 | 0.00 | bright, 4753 |
| 86 | Surdo Muted | 0.21 | 0.01 | low, 594 |
| 87 | Surdo Open | 1.66 | 0.01 | deep, 137 |

### Standard 3

| Key | Sound | Length | Loudest at | Tone |
|---|---|---|---|---|
| 27 | Filter Snap | 0.11 | 0.01 | low, 633 |
| 28 | Slap | 0.26 | 0.02 | bright, 3296 |
| 29 | Scratch Push | 0.18 | 0.10 | mid, 1404 |
| 30 | Scratch Pull | 0.23 | 0.06 | mid, 1781 |
| 31 | Sticks | 0.20 | 0.01 | very bright, 5051 |
| 32 | Square Click | 0.00 | 0.00 | low, 783 |
| 33 | TR-808 Click | 0.03 | 0.00 | mid, 1446 |
| 34 | TR-808 Click | 3.10 | 0.00 | very bright, 5091 |
| 35 | Standard Kick 2 | 0.18 | 0.04 | deep, 105 |
| 36 | Standard Kick 3 | 0.14 | 0.01 | deep, 89 |
| 37 | Jazz Rim Shot | 0.17 | 0.00 | mid, 1534 |
| 38 | Standard Snare 1 | 0.52 | 0.01 | mid, 1026 |
| 39 | Hand Clap | 0.25 | 0.01 | mid, 2041 |
| 40 | Standard Snare 3 | 0.57 | 0.01 | mid, 1309 |
| 41 | Standard Tom 5 | 16.61 | 0.01 | deep, 164 |
| 42 | Hi-Hat Closed Hard | 0.20 | 0.01 | very bright, 10394 |
| 43 | Standard Tom 5 | 14.80 | 0.00 | deep, 183 |
| 44 | Hi-Hat Pedal | 0.10 | 0.02 | very bright, 9443 |
| 45 | Standard Tom 4 | 12.79 | 0.00 | deep, 138 |
| 46 | Hi-Hat Open | 10.63 | 0.02 | very bright, 6940 |
| 47 | Standard Tom 3 | 10.67 | 0.01 | deep, 156 |
| 48 | Standard Tom 2 | 9.03 | 0.00 | deep, 193 |
| 49 | Crash Cymbal | 3.98 | 0.06 | bright, 4873 |
| 50 | Standard Tom 1 | 6.80 | 0.00 | deep, 257 |
| 51 | Ride Cymbal | 4.15 | 0.00 | mid, 2453 |
| 52 | Chinese Cymbal | 3.65 | 0.03 | mid, 2133 |
| 53 | Ride Bell | 2.80 | 0.02 | bright, 3558 |
| 54 | Tambourine | 0.99 | 0.01 | very bright, 8078 |
| 55 | Splash Cymbal | 1.76 | 0.07 | very bright, 5756 |
| 56 | Cowbell | 0.17 | 0.00 | mid, 1502 |
| 57 | Crash Cymbal | 3.35 | 0.05 | very bright, 5766 |
| 58 | Vibra Slap | 1.20 | 0.11 | bright, 4286 |
| 59 | Ride Cymbal | 3.92 | 0.00 | bright, 2574 |
| 60 | Bongo Rim | 0.12 | 0.01 | mid, 1209 |
| 61 | Bongo Tone | 0.13 | 0.00 | low, 408 |
| 62 | Conga High Muted | 0.08 | 0.01 | low, 740 |
| 63 | Conga High Open | 0.23 | 0.01 | deep, 304 |
| 64 | Tumba Low | 0.15 | 0.02 | deep, 267 |
| 65 | Timbale Rim | 0.35 | 0.01 | mid, 1855 |
| 66 | Timbale Low | 0.34 | 0.01 | mid, 1044 |
| 67 | Agogo | 0.11 | 0.00 | very bright, 6609 |
| 68 | Agogo | 0.14 | 0.00 | bright, 4984 |
| 69 | Cabasa | 0.09 | 0.03 | very bright, 6675 |
| 70 | Maracas | 0.18 | 0.03 | very bright, 11019 |
| 71 | Whistle Short | 0.09 | 0.07 | mid, 2468 |
| 72 | Whistle Long | 0.38 | 0.27 | mid, 2169 |
| 73 | Guiro Short | 0.05 | 0.01 | very bright, 5769 |
| 74 | Guiro Long | 0.30 | 0.24 | very bright, 5034 |
| 75 | Claves | 0.06 | 0.00 | mid, 2236 |
| 76 | Wood Block Med | 0.12 | 0.00 | mid, 1502 |
| 77 | Wood Block Med | 0.15 | 0.00 | mid, 1140 |
| 78 | Cuica Mute | 0.21 | 0.06 | low, 740 |
| 79 | Cuica Open | 0.29 | 0.04 | low, 499 |
| 80 | Triangle (Perc) | 0.06 | 0.01 | very bright, 7879 |
| 81 | Triangle (Perc) | 1.38 | 0.02 | very bright, 6842 |
| 82 | Shaker | 0.16 | 0.03 | very bright, 9484 |
| 83 | Jingle Bell | 0.44 | 0.07 | very bright, 6916 |
| 84 | Chimes | 17.75 | 0.71 | very bright, 7156 |
| 85 | Castanets | 0.04 | 0.00 | bright, 4753 |
| 86 | Surdo Muted | 0.21 | 0.01 | low, 594 |
| 87 | Surdo Open | 1.66 | 0.01 | deep, 137 |

### Room

| Key | Sound | Length | Loudest at | Tone |
|---|---|---|---|---|
| 27 | Filter Snap | 0.11 | 0.01 | low, 633 |
| 28 | Slap | 0.26 | 0.02 | bright, 3296 |
| 29 | Scratch Push | 0.18 | 0.10 | mid, 1404 |
| 30 | Scratch Pull | 0.23 | 0.06 | mid, 1781 |
| 31 | Sticks | 0.20 | 0.01 | very bright, 5051 |
| 32 | Square Click | 0.00 | 0.00 | low, 783 |
| 33 | TR-808 Click | 0.03 | 0.00 | mid, 1446 |
| 34 | TR-808 Click | 3.10 | 0.00 | very bright, 5091 |
| 35 | Standard Kick 2 | 0.18 | 0.04 | deep, 105 |
| 36 | Room Kick | 0.28 | 0.01 | deep, 113 |
| 37 | Jazz Rim Shot | 0.17 | 0.01 | mid, 1341 |
| 38 | Room Snare | 0.37 | 0.03 | low, 443 |
| 39 | Hand Clap | 0.25 | 0.01 | mid, 2041 |
| 40 | Standard Snare 3 | 0.57 | 0.02 | mid, 1226 |
| 41 | Room Tom 1 | 14.13 | 0.02 | deep, 180 |
| 42 | Hi-Hat Closed Hard | 0.21 | 0.01 | very bright, 9394 |
| 43 | Room Tom 1 | 12.61 | 0.02 | deep, 199 |
| 44 | Hi-Hat Pedal | 0.12 | 0.01 | very bright, 8194 |
| 45 | Room Tom 1 | 10.92 | 0.01 | deep, 213 |
| 46 | Hi-Hat Open | 10.66 | 0.02 | very bright, 6501 |
| 47 | Room Tom 2 | 9.11 | 0.01 | deep, 309 |
| 48 | Room Tom 2 | 7.76 | 0.01 | deep, 273 |
| 49 | Crash Cymbal | 3.98 | 0.06 | bright, 4873 |
| 50 | Room Tom 2 | 5.86 | 0.01 | deep, 386 |
| 51 | Ride Cymbal | 4.15 | 0.00 | mid, 2453 |
| 52 | Chinese Cymbal | 3.65 | 0.03 | mid, 2133 |
| 53 | Ride Bell | 2.80 | 0.02 | bright, 3558 |
| 54 | Tambourine | 0.99 | 0.01 | very bright, 8078 |
| 55 | Splash Cymbal | 1.76 | 0.07 | very bright, 5756 |
| 56 | Cowbell | 0.17 | 0.00 | mid, 1502 |
| 57 | Crash Cymbal | 3.35 | 0.05 | very bright, 5766 |
| 58 | Vibra Slap | 1.20 | 0.11 | bright, 4286 |
| 59 | Ride Cymbal | 3.92 | 0.00 | bright, 2574 |
| 60 | Bongo Rim | 0.12 | 0.01 | mid, 1209 |
| 61 | Bongo Tone | 0.13 | 0.00 | low, 408 |
| 62 | Conga High Muted | 0.08 | 0.01 | low, 740 |
| 63 | Conga High Open | 0.23 | 0.01 | deep, 304 |
| 64 | Tumba Low | 0.15 | 0.02 | deep, 267 |
| 65 | Timbale Rim | 0.35 | 0.01 | mid, 1855 |
| 66 | Timbale Low | 0.34 | 0.01 | mid, 1044 |
| 67 | Agogo | 0.11 | 0.00 | very bright, 6609 |
| 68 | Agogo | 0.14 | 0.00 | bright, 4984 |
| 69 | Cabasa | 0.09 | 0.03 | very bright, 6675 |
| 70 | Maracas | 0.18 | 0.03 | very bright, 11019 |
| 71 | Whistle Short | 0.09 | 0.07 | mid, 2468 |
| 72 | Whistle Long | 0.38 | 0.27 | mid, 2169 |
| 73 | Guiro Short | 0.05 | 0.01 | very bright, 5769 |
| 74 | Guiro Long | 0.30 | 0.24 | very bright, 5034 |
| 75 | Claves | 0.06 | 0.00 | mid, 2236 |
| 76 | Wood Block Med | 0.12 | 0.00 | mid, 1502 |
| 77 | Wood Block Med | 0.15 | 0.00 | mid, 1140 |
| 78 | Cuica Mute | 0.21 | 0.06 | low, 740 |
| 79 | Cuica Open | 0.29 | 0.04 | low, 499 |
| 80 | Triangle (Perc) | 0.06 | 0.01 | very bright, 7879 |
| 81 | Triangle (Perc) | 1.38 | 0.02 | very bright, 6842 |
| 82 | Shaker | 0.16 | 0.03 | very bright, 9484 |
| 83 | Jingle Bell | 0.44 | 0.07 | very bright, 6916 |
| 84 | Chimes | 17.75 | 0.71 | very bright, 7156 |
| 85 | Castanets | 0.04 | 0.00 | bright, 4753 |
| 86 | Surdo Muted | 0.21 | 0.01 | low, 594 |
| 87 | Surdo Open | 1.66 | 0.01 | deep, 137 |

### Power

| Key | Sound | Length | Loudest at | Tone |
|---|---|---|---|---|
| 27 | Filter Snap | 0.11 | 0.01 | low, 633 |
| 28 | Slap | 0.26 | 0.02 | bright, 3296 |
| 29 | Scratch Push | 0.18 | 0.10 | mid, 1404 |
| 30 | Scratch Pull | 0.23 | 0.06 | mid, 1781 |
| 31 | Sticks | 0.20 | 0.01 | very bright, 5051 |
| 32 | Square Click | 0.00 | 0.00 | low, 783 |
| 33 | TR-808 Click | 0.03 | 0.00 | mid, 1446 |
| 34 | TR-808 Click | 3.10 | 0.00 | very bright, 5091 |
| 35 | Gated Kick | 0.38 | 0.02 | deep, 120 |
| 36 | Power Kick | 0.38 | 0.01 | deep, 126 |
| 37 | Jazz Rim Shot | 0.16 | 0.00 | mid, 1494 |
| 38 | Standard Snare 1_v1 | 0.73 | 0.00 | low, 570 |
| 39 | Hand Clap | 0.25 | 0.01 | mid, 2041 |
| 40 | Power Snare 2 | 0.57 | 0.01 | mid, 1324 |
| 41 | Room Tom 1 | 14.13 | 0.02 | deep, 200 |
| 42 | Hi-Hat Closed Hard | 0.21 | 0.01 | very bright, 9456 |
| 43 | Room Tom 1 | 12.61 | 0.02 | deep, 223 |
| 44 | Hi-Hat Pedal | 0.11 | 0.01 | very bright, 8702 |
| 45 | Room Tom 1 | 10.92 | 0.01 | deep, 248 |
| 46 | Hi-Hat Open | 10.63 | 0.03 | very bright, 6255 |
| 47 | Room Tom 2 | 9.11 | 0.01 | deep, 327 |
| 48 | Room Tom 2 | 7.76 | 0.01 | deep, 301 |
| 49 | Crash Cymbal | 4.21 | 0.07 | bright, 4593 |
| 50 | Room Tom 2 | 5.86 | 0.01 | low, 457 |
| 51 | Ride Cymbal | 4.15 | 0.00 | mid, 2453 |
| 52 | Chinese Cymbal | 3.65 | 0.03 | mid, 2133 |
| 53 | Ride Bell | 2.80 | 0.02 | bright, 3558 |
| 54 | Tambourine | 0.99 | 0.01 | very bright, 8078 |
| 55 | Splash Cymbal | 1.76 | 0.07 | very bright, 5756 |
| 56 | Cowbell | 0.17 | 0.00 | mid, 1502 |
| 57 | Crash Cymbal | 3.55 | 0.06 | very bright, 5448 |
| 58 | Vibra Slap | 1.20 | 0.11 | bright, 4286 |
| 59 | Ride Cymbal | 3.92 | 0.00 | bright, 2574 |
| 60 | Bongo Rim | 0.12 | 0.01 | mid, 1209 |
| 61 | Bongo Tone | 0.13 | 0.00 | low, 408 |
| 62 | Conga High Muted | 0.08 | 0.01 | low, 740 |
| 63 | Conga High Open | 0.23 | 0.01 | deep, 304 |
| 64 | Tumba Low | 0.15 | 0.02 | deep, 267 |
| 65 | Timbale Rim | 0.35 | 0.01 | mid, 1855 |
| 66 | Timbale Low | 0.34 | 0.01 | mid, 1044 |
| 67 | Agogo | 0.11 | 0.00 | very bright, 6609 |
| 68 | Agogo | 0.14 | 0.00 | bright, 4984 |
| 69 | Cabasa | 0.09 | 0.03 | very bright, 6675 |
| 70 | Maracas | 0.18 | 0.03 | very bright, 11019 |
| 71 | Whistle Short | 0.09 | 0.07 | mid, 2468 |
| 72 | Whistle Long | 0.38 | 0.27 | mid, 2169 |
| 73 | Guiro Short | 0.05 | 0.01 | very bright, 5769 |
| 74 | Guiro Long | 0.30 | 0.24 | very bright, 5034 |
| 75 | Claves | 0.06 | 0.00 | mid, 2236 |
| 76 | Wood Block Med | 0.12 | 0.00 | mid, 1502 |
| 77 | Wood Block Med | 0.15 | 0.00 | mid, 1140 |
| 78 | Cuica Mute | 0.21 | 0.06 | low, 740 |
| 79 | Cuica Open | 0.29 | 0.04 | low, 499 |
| 80 | Triangle (Perc) | 0.06 | 0.01 | very bright, 7879 |
| 81 | Triangle (Perc) | 1.38 | 0.02 | very bright, 6842 |
| 82 | Shaker | 0.16 | 0.03 | very bright, 9484 |
| 83 | Jingle Bell | 0.44 | 0.07 | very bright, 6916 |
| 84 | Chimes | 17.75 | 0.71 | very bright, 7156 |
| 85 | Castanets | 0.04 | 0.00 | bright, 4753 |
| 86 | Surdo Muted | 0.21 | 0.01 | low, 594 |
| 87 | Surdo Open | 1.66 | 0.01 | deep, 137 |

### Electronic

| Key | Sound | Length | Loudest at | Tone |
|---|---|---|---|---|
| 21 | WhiteNoiseWave | 0.07 | 0.05 | very bright, 9093 |
| 23 | FilterSnap | 0.19 | 0.01 | very bright, 5175 |
| 24 | WhiteNoiseWave | 0.98 | 0.01 | very bright, 6453 |
| 27 | Filter Snap | 0.11 | 0.01 | low, 633 |
| 28 | Slap | 0.26 | 0.02 | bright, 3296 |
| 29 | Scratch Push | 0.18 | 0.10 | mid, 1404 |
| 30 | Scratch Pull | 0.23 | 0.06 | mid, 1781 |
| 31 | Sticks | 0.20 | 0.01 | very bright, 5051 |
| 32 | Square Click | 0.00 | 0.00 | low, 783 |
| 33 | TR-808 Click | 0.03 | 0.00 | mid, 1446 |
| 34 | TR-808 Click | 3.10 | 0.00 | very bright, 5091 |
| 35 | Standard Kick 2 | 0.18 | 0.04 | deep, 105 |
| 36 | Electronic Kick | 0.30 | 0.00 | deep, 103 |
| 37 | Jazz Rim Shot | 0.17 | 0.00 | mid, 1534 |
| 38 | Electric Snare | 0.30 | 0.00 | mid, 1156 |
| 39 | Synth Hand Clap | 0.28 | 0.00 | mid, 2335 |
| 40 | Power Snare 2 | 0.43 | 0.07 | mid, 1281 |
| 41 | Electric Tom | 0.47 | 0.01 | deep, 340 |
| 42 | Hi-Hat Closed Hard | 0.18 | 0.00 | very bright, 10417 |
| 43 | Electric Tom | 0.42 | 0.01 | deep, 381 |
| 44 | Hi-Hat Pedal | 0.09 | 0.01 | very bright, 10262 |
| 45 | Electric Tom | 0.35 | 0.01 | low, 454 |
| 46 | TR-808 Hat 3 | 1.16 | 0.01 | very bright, 9858 |
| 47 | Electric Tom | 0.30 | 0.01 | low, 538 |
| 48 | Electric Tom | 0.24 | 0.01 | low, 651 |
| 49 | Crash Cymbal | 3.98 | 0.06 | bright, 4873 |
| 50 | Electric Tom | 0.20 | 0.01 | low, 763 |
| 51 | Ride Cymbal | 4.15 | 0.00 | mid, 2453 |
| 52 | Reverse Cymbal | 1.41 | 1.36 | bright, 4303 |
| 53 | Ride Bell | 2.80 | 0.02 | bright, 3558 |
| 54 | Tambourine | 0.99 | 0.01 | very bright, 8078 |
| 55 | Splash Cymbal | 1.76 | 0.07 | very bright, 5756 |
| 56 | Cowbell | 0.17 | 0.00 | mid, 1502 |
| 57 | Crash Cymbal | 3.35 | 0.05 | very bright, 5766 |
| 58 | Vibra Slap | 1.20 | 0.11 | bright, 4286 |
| 59 | Ride Cymbal | 3.92 | 0.00 | bright, 2574 |
| 60 | Bongo Rim | 0.12 | 0.01 | mid, 1209 |
| 61 | Bongo Tone | 0.13 | 0.00 | low, 408 |
| 62 | Conga High Muted | 0.08 | 0.01 | low, 740 |
| 63 | Conga High Open | 0.23 | 0.01 | deep, 304 |
| 64 | Tumba Low | 0.15 | 0.02 | deep, 267 |
| 65 | Timbale Rim | 0.35 | 0.01 | mid, 1855 |
| 66 | Timbale Low | 0.34 | 0.01 | mid, 1044 |
| 67 | Agogo | 0.11 | 0.00 | very bright, 6609 |
| 68 | Agogo | 0.14 | 0.00 | bright, 4984 |
| 69 | Cabasa | 0.09 | 0.03 | very bright, 6675 |
| 70 | Maracas | 0.18 | 0.03 | very bright, 11019 |
| 71 | Whistle Short | 0.09 | 0.07 | mid, 2468 |
| 72 | Whistle Long | 0.38 | 0.27 | mid, 2169 |
| 73 | Guiro Short | 0.05 | 0.01 | very bright, 5769 |
| 74 | Guiro Long | 0.30 | 0.24 | very bright, 5034 |
| 75 | Claves | 0.06 | 0.00 | mid, 2236 |
| 76 | Wood Block Med | 0.12 | 0.00 | mid, 1502 |
| 77 | Wood Block Med | 0.15 | 0.00 | mid, 1140 |
| 78 | Cuica Mute | 0.21 | 0.06 | low, 740 |
| 79 | Cuica Open | 0.29 | 0.04 | low, 499 |
| 80 | Triangle (Perc) | 0.06 | 0.01 | very bright, 7879 |
| 81 | Triangle (Perc) | 1.38 | 0.02 | very bright, 6842 |
| 82 | Shaker | 0.16 | 0.03 | very bright, 9484 |
| 83 | Jingle Bell | 0.44 | 0.07 | very bright, 6916 |
| 84 | Chimes | 17.75 | 0.71 | very bright, 7156 |
| 85 | Castanets | 0.04 | 0.00 | bright, 4753 |
| 86 | Surdo Muted | 0.21 | 0.01 | low, 594 |
| 87 | Surdo Open | 1.66 | 0.01 | deep, 137 |

### 808/909

| Key | Sound | Length | Loudest at | Tone |
|---|---|---|---|---|
| 21 | WhiteNoiseWave | 0.07 | 0.05 | very bright, 9093 |
| 23 | FilterSnap | 0.19 | 0.01 | very bright, 5175 |
| 24 | WhiteNoiseWave | 0.98 | 0.01 | very bright, 6453 |
| 27 | Filter Snap | 0.11 | 0.01 | low, 633 |
| 28 | Slap | 0.26 | 0.02 | bright, 3296 |
| 29 | TR-909 Scratch Pull | 0.10 | 0.08 | mid, 1778 |
| 30 | TR-909 Scratch Push | 0.10 | 0.02 | mid, 1847 |
| 31 | Sticks | 0.20 | 0.01 | very bright, 5051 |
| 32 | Square Click | 0.00 | 0.00 | low, 783 |
| 33 | TR-808 Click | 0.03 | 0.00 | mid, 1446 |
| 34 | TR-808 Click | 3.10 | 0.00 | very bright, 5091 |
| 35 | TR-808 Kick | 1.82 | 0.01 | deep, 60 |
| 36 | TR-909 Kick | 0.26 | 0.05 | deep, 86 |
| 37 | TR-808 Click | 0.04 | 0.00 | mid, 1332 |
| 38 | TR-808 Snare | 0.16 | 0.00 | mid, 1581 |
| 39 | TR-808 Clap | 0.11 | 0.03 | bright, 3062 |
| 40 | TR-909 Snare 1 | 0.29 | 0.01 | mid, 2306 |
| 41 | Sine-93.75Hz | 0.29 | 0.01 | deep, 140 |
| 42 | TR-808 Hat 1 | 0.07 | 0.00 | very bright, 10223 |
| 43 | Sine-93.75Hz | 0.29 | 0.00 | deep, 175 |
| 44 | TR-808 Hat 2 | 0.07 | 0.01 | very bright, 10233 |
| 45 | Sine-187.5Hz | 0.28 | 0.00 | deep, 221 |
| 46 | TR-808 Hat 3 | 0.63 | 0.00 | very bright, 8189 |
| 47 | Sine-187.5Hz | 0.28 | 0.00 | deep, 279 |
| 48 | Sine-187.5Hz | 0.29 | 0.00 | deep, 331 |
| 49 | TR-808 Cymbal | 0.96 | 0.01 | very bright, 7670 |
| 50 | Sine-187.5Hz | 0.29 | 0.00 | low, 418 |
| 51 | TR-808 Cymbal | 0.74 | 0.00 | very bright, 9686 |
| 52 | Chinese Cymbal | 3.65 | 0.03 | mid, 2133 |
| 53 | Ride Bell | 2.80 | 0.02 | bright, 3558 |
| 54 | Tambourine | 0.99 | 0.01 | very bright, 8078 |
| 55 | Splash Cymbal | 1.76 | 0.07 | very bright, 5756 |
| 56 | TR-808 Cowbell | 0.72 | 0.01 | low, 842 |
| 57 | TR-808 Cymbal | 0.96 | 0.01 | very bright, 7670 |
| 58 | Vibra Slap | 1.20 | 0.11 | bright, 4286 |
| 59 | Ride Cymbal | 3.69 | 0.00 | bright, 2689 |
| 60 | Bongo Rim | 0.12 | 0.01 | mid, 1209 |
| 61 | Bongo Tone | 0.13 | 0.00 | low, 408 |
| 62 | Sine-750Hz | 0.34 | 0.00 | low, 417 |
| 63 | Sine-750Hz | 0.34 | 0.00 | deep, 263 |
| 64 | Sine-750Hz | 0.34 | 0.00 | deep, 187 |
| 65 | Timbale Rim | 0.35 | 0.01 | mid, 1855 |
| 66 | Timbale Low | 0.34 | 0.01 | mid, 1044 |
| 67 | Agogo | 0.11 | 0.00 | very bright, 6609 |
| 68 | Agogo | 0.14 | 0.00 | bright, 4984 |
| 69 | Cabasa | 0.09 | 0.03 | very bright, 6675 |
| 70 | Maracas | 0.18 | 0.03 | very bright, 11019 |
| 71 | Whistle Short | 0.09 | 0.07 | mid, 2468 |
| 72 | Whistle Long | 0.38 | 0.27 | mid, 2169 |
| 73 | Guiro Short | 0.05 | 0.01 | very bright, 5769 |
| 74 | Guiro Long | 0.30 | 0.24 | very bright, 5034 |
| 75 | Claves | 0.06 | 0.00 | mid, 2236 |
| 76 | Wood Block Med | 0.12 | 0.00 | mid, 1502 |
| 77 | Wood Block Med | 0.15 | 0.00 | mid, 1140 |
| 78 | Cuica Mute | 0.21 | 0.06 | low, 740 |
| 79 | Cuica Open | 0.29 | 0.04 | low, 499 |
| 80 | Triangle (Perc) | 0.06 | 0.01 | very bright, 7879 |
| 81 | Triangle (Perc) | 1.38 | 0.02 | very bright, 6842 |
| 82 | Shaker | 0.16 | 0.03 | very bright, 9484 |
| 83 | Jingle Bell | 0.44 | 0.07 | very bright, 6916 |
| 84 | Chimes | 17.75 | 0.71 | very bright, 7156 |
| 85 | Castanets | 0.04 | 0.00 | bright, 4753 |
| 86 | Surdo Muted | 0.21 | 0.01 | low, 594 |
| 87 | Surdo Open | 1.66 | 0.01 | deep, 137 |

### Dance

| Key | Sound | Length | Loudest at | Tone |
|---|---|---|---|---|
| 21 | WhiteNoiseWave | 0.07 | 0.05 | very bright, 9093 |
| 23 | FilterSnap | 0.19 | 0.01 | very bright, 5175 |
| 24 | WhiteNoiseWave | 0.98 | 0.01 | very bright, 6453 |
| 27 | Filter Snap | 0.11 | 0.01 | low, 633 |
| 28 | Slap | 0.26 | 0.02 | bright, 3296 |
| 29 | Scratch Push | 0.18 | 0.10 | mid, 1404 |
| 30 | Scratch Pull | 0.23 | 0.06 | mid, 1781 |
| 31 | Sticks | 0.20 | 0.01 | very bright, 5051 |
| 32 | Square Click | 0.00 | 0.00 | low, 783 |
| 33 | TR-808 Click | 0.03 | 0.00 | mid, 1446 |
| 34 | TR-808 Click | 3.10 | 0.00 | very bright, 5091 |
| 35 | Standard Kick 2 | 0.18 | 0.04 | deep, 105 |
| 36 | TR-909 Kick | 0.17 | 0.03 | deep, 144 |
| 37 | Jazz Rim Shot | 0.17 | 0.00 | mid, 1534 |
| 38 | Dance Snare | 0.29 | 0.01 | mid, 1545 |
| 39 | Synth Hand Clap | 0.28 | 0.00 | mid, 2335 |
| 40 | TR-909 Snare 1 | 0.29 | 0.01 | mid, 2306 |
| 41 | Electric Tom | 0.47 | 0.01 | deep, 340 |
| 42 | Hi-Hat Closed Hard | 0.18 | 0.00 | very bright, 10417 |
| 43 | Electric Tom | 0.42 | 0.01 | deep, 381 |
| 44 | Hi-Hat Pedal | 0.09 | 0.01 | very bright, 10262 |
| 45 | Electric Tom | 0.35 | 0.01 | low, 454 |
| 46 | TR-808 Hat 3 | 1.16 | 0.01 | very bright, 9858 |
| 47 | Electric Tom | 0.30 | 0.01 | low, 538 |
| 48 | Electric Tom | 0.24 | 0.01 | low, 651 |
| 49 | Crash Cymbal | 3.98 | 0.06 | bright, 4873 |
| 50 | Electric Tom | 0.20 | 0.01 | low, 763 |
| 51 | Ride Cymbal | 4.15 | 0.00 | mid, 2453 |
| 52 | Reverse Cymbal | 1.41 | 1.36 | bright, 4303 |
| 53 | Ride Bell | 2.80 | 0.02 | bright, 3558 |
| 54 | Tambourine | 0.99 | 0.01 | very bright, 8078 |
| 55 | Splash Cymbal | 1.76 | 0.07 | very bright, 5756 |
| 56 | Cowbell | 0.17 | 0.00 | mid, 1502 |
| 57 | Crash Cymbal | 3.35 | 0.05 | very bright, 5766 |
| 58 | Vibra Slap | 1.20 | 0.11 | bright, 4286 |
| 59 | Ride Cymbal | 3.92 | 0.00 | bright, 2574 |
| 60 | Bongo Rim | 0.12 | 0.01 | mid, 1209 |
| 61 | Bongo Tone | 0.13 | 0.00 | low, 408 |
| 62 | Conga High Muted | 0.08 | 0.01 | low, 740 |
| 63 | Conga High Open | 0.23 | 0.01 | deep, 304 |
| 64 | Tumba Low | 0.15 | 0.02 | deep, 267 |
| 65 | Timbale Rim | 0.35 | 0.01 | mid, 1855 |
| 66 | Timbale Low | 0.34 | 0.01 | mid, 1044 |
| 67 | Agogo | 0.11 | 0.00 | very bright, 6609 |
| 68 | Agogo | 0.14 | 0.00 | bright, 4984 |
| 69 | Cabasa | 0.09 | 0.03 | very bright, 6675 |
| 70 | Maracas | 0.18 | 0.03 | very bright, 11019 |
| 71 | Whistle Short | 0.09 | 0.07 | mid, 2468 |
| 72 | Whistle Long | 0.38 | 0.27 | mid, 2169 |
| 73 | Guiro Short | 0.05 | 0.01 | very bright, 5769 |
| 74 | Guiro Long | 0.30 | 0.24 | very bright, 5034 |
| 75 | Claves | 0.06 | 0.00 | mid, 2236 |
| 76 | Wood Block Med | 0.12 | 0.00 | mid, 1502 |
| 77 | Wood Block Med | 0.15 | 0.00 | mid, 1140 |
| 78 | Cuica Mute | 0.21 | 0.06 | low, 740 |
| 79 | Cuica Open | 0.29 | 0.04 | low, 499 |
| 80 | Triangle (Perc) | 0.06 | 0.01 | very bright, 7879 |
| 81 | Triangle (Perc) | 1.38 | 0.02 | very bright, 6842 |
| 82 | Shaker | 0.16 | 0.03 | very bright, 9484 |
| 83 | Jingle Bell | 0.44 | 0.07 | very bright, 6916 |
| 84 | Chimes | 17.75 | 0.71 | very bright, 7156 |
| 85 | Castanets | 0.04 | 0.00 | bright, 4753 |
| 86 | Surdo Muted | 0.21 | 0.01 | low, 594 |
| 87 | Surdo Open | 1.66 | 0.01 | deep, 137 |

### Jazz

| Key | Sound | Length | Loudest at | Tone |
|---|---|---|---|---|
| 24 | Crash Cymbal | 3.91 | 0.14 | very bright, 5169 |
| 27 | Filter Snap | 0.11 | 0.01 | low, 633 |
| 28 | Slap | 0.26 | 0.02 | bright, 3296 |
| 29 | Scratch Push | 0.18 | 0.10 | mid, 1404 |
| 30 | Scratch Pull | 0.23 | 0.06 | mid, 1781 |
| 31 | Sticks | 0.20 | 0.01 | very bright, 5051 |
| 32 | Square Click | 0.00 | 0.00 | low, 783 |
| 33 | TR-808 Click | 0.03 | 0.00 | mid, 1446 |
| 34 | TR-808 Click | 3.10 | 0.00 | very bright, 5091 |
| 35 | Standard Kick 2 | 0.18 | 0.04 | deep, 105 |
| 36 | Jazz Bass Drum | 0.61 | 0.02 | deep, 67 |
| 37 | Jazz Rim Shot | 0.17 | 0.00 | mid, 1373 |
| 38 | Jazz Snare Soft 1 | 0.38 | 0.01 | low, 600 |
| 39 | Hand Clap | 0.25 | 0.01 | mid, 2041 |
| 40 | Brush Snare | 0.52 | 0.00 | mid, 1762 |
| 41 | Standard Tom 5 | 16.61 | 0.01 | deep, 164 |
| 42 | Hi-Hat Closed Hard | 0.20 | 0.01 | very bright, 10394 |
| 43 | Standard Tom 5 | 14.80 | 0.00 | deep, 183 |
| 44 | Hi-Hat Pedal | 0.10 | 0.02 | very bright, 9443 |
| 45 | Standard Tom 4 | 12.79 | 0.00 | deep, 138 |
| 46 | Hi-Hat Open | 10.63 | 0.02 | very bright, 6940 |
| 47 | Standard Tom 3 | 10.67 | 0.01 | deep, 156 |
| 48 | Standard Tom 2 | 9.03 | 0.00 | deep, 193 |
| 49 | Crash Cymbal | 3.98 | 0.06 | bright, 4873 |
| 50 | Standard Tom 1 | 6.80 | 0.00 | deep, 257 |
| 51 | Ride Cymbal | 4.15 | 0.00 | mid, 2453 |
| 52 | Chinese Cymbal | 3.65 | 0.03 | mid, 2133 |
| 53 | Ride Bell | 2.80 | 0.02 | bright, 3558 |
| 54 | Tambourine | 0.99 | 0.01 | very bright, 8078 |
| 55 | Splash Cymbal | 1.76 | 0.07 | very bright, 5756 |
| 56 | Cowbell | 0.17 | 0.00 | mid, 1502 |
| 57 | Crash Cymbal | 3.35 | 0.05 | very bright, 5766 |
| 58 | Vibra Slap | 1.20 | 0.11 | bright, 4286 |
| 59 | Ride Cymbal | 3.92 | 0.00 | bright, 2574 |
| 60 | Bongo Rim | 0.12 | 0.01 | mid, 1209 |
| 61 | Bongo Tone | 0.13 | 0.00 | low, 408 |
| 62 | Conga High Muted | 0.08 | 0.01 | low, 740 |
| 63 | Conga High Open | 0.23 | 0.01 | deep, 304 |
| 64 | Tumba Low | 0.15 | 0.02 | deep, 267 |
| 65 | Timbale Rim | 0.35 | 0.01 | mid, 1855 |
| 66 | Timbale Low | 0.34 | 0.01 | mid, 1044 |
| 67 | Agogo | 0.11 | 0.00 | very bright, 6609 |
| 68 | Agogo | 0.14 | 0.00 | bright, 4984 |
| 69 | Cabasa | 0.09 | 0.03 | very bright, 6675 |
| 70 | Maracas | 0.18 | 0.03 | very bright, 11019 |
| 71 | Whistle Short | 0.09 | 0.07 | mid, 2468 |
| 72 | Whistle Long | 0.38 | 0.27 | mid, 2169 |
| 73 | Guiro Short | 0.05 | 0.01 | very bright, 5769 |
| 74 | Guiro Long | 0.30 | 0.24 | very bright, 5034 |
| 75 | Claves | 0.06 | 0.00 | mid, 2236 |
| 76 | Wood Block Med | 0.12 | 0.00 | mid, 1502 |
| 77 | Wood Block Med | 0.15 | 0.00 | mid, 1140 |
| 78 | Cuica Mute | 0.21 | 0.06 | low, 740 |
| 79 | Cuica Open | 0.29 | 0.04 | low, 499 |
| 80 | Triangle (Perc) | 0.06 | 0.01 | very bright, 7879 |
| 81 | Triangle (Perc) | 1.38 | 0.02 | very bright, 6842 |
| 82 | Shaker | 0.16 | 0.03 | very bright, 9484 |
| 83 | Jingle Bell | 0.44 | 0.07 | very bright, 6916 |
| 84 | Chimes | 17.75 | 0.71 | very bright, 7156 |
| 85 | Castanets | 0.04 | 0.00 | bright, 4753 |
| 86 | Surdo Muted | 0.21 | 0.01 | low, 594 |
| 87 | Surdo Open | 1.66 | 0.01 | deep, 137 |

### Brush

| Key | Sound | Length | Loudest at | Tone |
|---|---|---|---|---|
| 27 | Filter Snap | 0.11 | 0.01 | low, 633 |
| 28 | Slap | 0.26 | 0.02 | bright, 3296 |
| 29 | Scratch Push | 0.18 | 0.10 | mid, 1404 |
| 30 | Scratch Pull | 0.23 | 0.06 | mid, 1781 |
| 31 | Sticks | 0.20 | 0.01 | very bright, 5051 |
| 32 | Square Click | 0.00 | 0.00 | low, 783 |
| 33 | TR-808 Click | 0.03 | 0.00 | mid, 1446 |
| 34 | TR-808 Click | 3.10 | 0.00 | very bright, 5091 |
| 35 | Standard Kick 2 | 0.18 | 0.04 | deep, 105 |
| 36 | Jazz Bass Drum | 0.61 | 0.02 | deep, 67 |
| 37 | Jazz Rim Shot | 0.17 | 0.00 | mid, 1373 |
| 38 | Brush Snare | 0.16 | 0.01 | mid, 1096 |
| 39 | Brush Snare | 0.52 | 0.00 | mid, 2129 |
| 40 | Brush Swirl | 0.79 | 0.26 | bright, 4226 |
| 41 | Brushed Tom | 14.13 | 0.01 | deep, 197 |
| 42 | Hi-Hat Closed Hard | 0.20 | 0.01 | very bright, 10394 |
| 43 | Brushed Tom | 12.61 | 0.01 | deep, 223 |
| 44 | Hi-Hat Pedal | 0.10 | 0.02 | very bright, 9443 |
| 45 | Brushed Tom | 10.92 | 0.01 | deep, 189 |
| 46 | Hi-Hat Open | 10.63 | 0.02 | very bright, 6940 |
| 47 | Brushed Tom | 9.13 | 0.01 | deep, 217 |
| 48 | Brushed Tom | 7.76 | 0.01 | deep, 250 |
| 49 | Crash Cymbal | 3.98 | 0.06 | bright, 4873 |
| 50 | Brushed Tom | 5.86 | 0.01 | deep, 350 |
| 51 | Ride Cymbal | 4.15 | 0.00 | mid, 2453 |
| 52 | Chinese Cymbal | 3.65 | 0.03 | mid, 2133 |
| 53 | Ride Bell | 2.80 | 0.02 | bright, 3558 |
| 54 | Tambourine | 0.99 | 0.01 | very bright, 8078 |
| 55 | Splash Cymbal | 1.76 | 0.07 | very bright, 5756 |
| 56 | Cowbell | 0.17 | 0.00 | mid, 1502 |
| 57 | Crash Cymbal | 3.35 | 0.05 | very bright, 5766 |
| 58 | Vibra Slap | 1.20 | 0.11 | bright, 4286 |
| 59 | Ride Cymbal | 3.92 | 0.00 | bright, 2574 |
| 60 | Bongo Rim | 0.12 | 0.01 | mid, 1209 |
| 61 | Bongo Tone | 0.13 | 0.00 | low, 408 |
| 62 | Conga High Muted | 0.08 | 0.01 | low, 740 |
| 63 | Conga High Open | 0.23 | 0.01 | deep, 304 |
| 64 | Tumba Low | 0.15 | 0.02 | deep, 267 |
| 65 | Timbale Rim | 0.35 | 0.01 | mid, 1855 |
| 66 | Timbale Low | 0.34 | 0.01 | mid, 1044 |
| 67 | Agogo | 0.11 | 0.00 | very bright, 6609 |
| 68 | Agogo | 0.14 | 0.00 | bright, 4984 |
| 69 | Cabasa | 0.09 | 0.03 | very bright, 6675 |
| 70 | Maracas | 0.18 | 0.03 | very bright, 11019 |
| 71 | Whistle Short | 0.09 | 0.07 | mid, 2468 |
| 72 | Whistle Long | 0.38 | 0.27 | mid, 2169 |
| 73 | Guiro Short | 0.05 | 0.01 | very bright, 5769 |
| 74 | Guiro Long | 0.30 | 0.24 | very bright, 5034 |
| 75 | Claves | 0.06 | 0.00 | mid, 2236 |
| 76 | Wood Block Med | 0.12 | 0.00 | mid, 1502 |
| 77 | Wood Block Med | 0.15 | 0.00 | mid, 1140 |
| 78 | Cuica Mute | 0.21 | 0.06 | low, 740 |
| 79 | Cuica Open | 0.29 | 0.04 | low, 499 |
| 80 | Triangle (Perc) | 0.06 | 0.01 | very bright, 7879 |
| 81 | Triangle (Perc) | 1.38 | 0.02 | very bright, 6842 |
| 82 | Shaker | 0.16 | 0.03 | very bright, 9484 |
| 83 | Jingle Bell | 0.44 | 0.07 | very bright, 6916 |
| 84 | Chimes | 17.75 | 0.71 | very bright, 7156 |
| 85 | Castanets | 0.04 | 0.00 | bright, 4753 |
| 86 | Surdo Muted | 0.21 | 0.01 | low, 594 |
| 87 | Surdo Open | 1.66 | 0.01 | deep, 137 |

### Orchestral

| Key | Sound | Length | Loudest at | Tone |
|---|---|---|---|---|
| 27 | Hi-Hat Closed Hard | 0.20 | 0.01 | very bright, 10394 |
| 28 | Hi-Hat Pedal | 0.10 | 0.02 | very bright, 9443 |
| 29 | Hi-Hat Open | 10.65 | 0.02 | very bright, 6940 |
| 30 | Ride Cymbal | 4.15 | 0.00 | mid, 2453 |
| 31 | Sticks | 0.20 | 0.01 | very bright, 5051 |
| 32 | Square Click | 0.00 | 0.00 | low, 783 |
| 33 | TR-808 Click | 0.03 | 0.00 | mid, 1446 |
| 34 | TR-808 Click | 3.10 | 0.00 | very bright, 5091 |
| 35 | Taiko Drum | 1.34 | 0.02 | deep, 87 |
| 36 | Taiko Drum | 3.54 | 0.05 | deep, 81 |
| 37 | Rim Shot | 0.17 | 0.00 | mid, 1534 |
| 38 | Standard Snare 4 | 0.48 | 0.01 | mid, 1306 |
| 39 | Castanets | 0.04 | 0.00 | bright, 4853 |
| 40 | Standard Snare 4 | 0.48 | 0.01 | mid, 1306 |
| 41 | Timpani Hard | 5.55 | 0.02 | deep, 237 |
| 42 | Timpani Hard | 5.29 | 0.02 | deep, 250 |
| 43 | Timpani Hard | 5.04 | 0.01 | deep, 264 |
| 44 | Timpani Hard | 4.80 | 0.01 | deep, 279 |
| 45 | Timpani Hard | 4.57 | 0.01 | deep, 295 |
| 46 | Timpani Hard | 4.36 | 0.01 | deep, 312 |
| 47 | Timpani Hard | 4.15 | 0.01 | deep, 329 |
| 48 | Timpani Hard | 3.95 | 0.01 | deep, 348 |
| 49 | Timpani Hard | 3.76 | 0.01 | deep, 368 |
| 50 | Timpani Hard | 3.59 | 0.01 | deep, 389 |
| 51 | Timpani Hard | 3.42 | 0.01 | low, 411 |
| 52 | Timpani Hard | 3.26 | 0.01 | low, 434 |
| 53 | Timpani Hard | 3.10 | 0.01 | low, 458 |
| 54 | Tambourine | 0.99 | 0.01 | very bright, 8078 |
| 55 | Splash Cymbal | 1.76 | 0.07 | very bright, 5756 |
| 56 | Cowbell | 0.17 | 0.00 | mid, 1502 |
| 57 | Crash Cymbal | 3.75 | 0.07 | very bright, 5149 |
| 58 | Vibra Slap | 1.20 | 0.11 | bright, 4286 |
| 59 | Orchestral Cymbal | 2.26 | 0.02 | bright, 4536 |
| 60 | Bongo Rim | 0.12 | 0.01 | mid, 1209 |
| 61 | Bongo Tone | 0.13 | 0.00 | low, 408 |
| 62 | Conga High Muted | 0.08 | 0.01 | low, 740 |
| 63 | Conga High Open | 0.23 | 0.01 | deep, 304 |
| 64 | Tumba Low | 0.15 | 0.02 | deep, 267 |
| 65 | Timbale Rim | 0.35 | 0.01 | mid, 1855 |
| 66 | Timbale Low | 0.34 | 0.01 | mid, 1044 |
| 67 | Agogo | 0.11 | 0.00 | very bright, 6609 |
| 68 | Agogo | 0.14 | 0.00 | bright, 4984 |
| 69 | Cabasa | 0.09 | 0.03 | very bright, 6675 |
| 70 | Maracas | 0.18 | 0.03 | very bright, 11019 |
| 71 | Whistle Short | 0.09 | 0.07 | mid, 2468 |
| 72 | Whistle Long | 0.38 | 0.27 | mid, 2169 |
| 73 | Guiro Short | 0.05 | 0.01 | very bright, 5769 |
| 74 | Guiro Long | 0.30 | 0.24 | very bright, 5034 |
| 75 | Claves | 0.06 | 0.00 | mid, 2236 |
| 76 | Wood Block Med | 0.12 | 0.00 | mid, 1502 |
| 77 | Wood Block Med | 0.15 | 0.00 | mid, 1140 |
| 78 | Cuica Mute | 0.21 | 0.06 | low, 740 |
| 79 | Cuica Open | 0.29 | 0.04 | low, 499 |
| 80 | Triangle (Perc) | 0.06 | 0.01 | very bright, 7879 |
| 81 | Triangle (Perc) | 1.38 | 0.02 | very bright, 6842 |
| 82 | Shaker | 0.16 | 0.03 | very bright, 9484 |
| 83 | Jingle Bell | 0.44 | 0.07 | very bright, 6916 |
| 84 | Chimes | 17.75 | 0.71 | very bright, 7156 |
| 85 | Castanets | 0.04 | 0.00 | bright, 4753 |
| 86 | Surdo Muted | 0.21 | 0.01 | low, 594 |
| 87 | Surdo Open | 1.66 | 0.01 | deep, 137 |
| 88 | Applause | 300.00 | 1.71 | bright, 2660 |

### SFX

| Key | Sound | Length | Loudest at | Tone |
|---|---|---|---|---|
| 39 | Filter Snap | 0.11 | 0.01 | low, 633 |
| 40 | Slap | 0.26 | 0.02 | bright, 3296 |
| 41 | Scratch Push | 0.18 | 0.10 | mid, 1404 |
| 42 | Scratch Pull | 0.23 | 0.06 | mid, 1781 |
| 43 | Sticks | 0.20 | 0.01 | very bright, 5051 |
| 44 | Square Click | 0.00 | 0.00 | low, 783 |
| 45 | TR-808 Click | 0.03 | 0.00 | mid, 1446 |
| 46 | TR-808 Click | 2.93 | 0.00 | very bright, 5091 |
| 47 | Fret Slide | 0.23 | 0.07 | bright, 3034 |
| 48 | Gtr Cut Up | 0.10 | 0.02 | low, 780 |
| 49 | Gtr Cut Down | 0.13 | 0.01 | low, 936 |
| 50 | Gtr Slap | 0.10 | 0.00 | deep, 118 |
| 51 | Gtr Click | 0.01 | 0.01 | mid, 1585 |
| 52 | Laughing | 0.92 | 0.39 | mid, 1490 |
| 53 | Scream | 0.85 | 0.59 | mid, 1974 |
| 54 | Punch | 0.31 | 0.06 | deep, 390 |
| 55 | Heartbeat | 0.96 | 0.04 | deep, 177 |
| 56 | Foot Step | 0.16 | 0.00 | low, 410 |
| 57 | Foot Step | 0.15 | 0.00 | low, 421 |
| 58 | Applause | 300.00 | 186.60 | bright, 2668 |
| 59 | Door Creak | 0.93 | 0.11 | mid, 2486 |
| 60 | Door Slam | 0.46 | 0.06 | mid, 1165 |
| 61 | Scratch Pull | 0.24 | 0.07 | mid, 1682 |
| 62 | Windchimes | 300.00 | 254.85 | very bright, 6755 |
| 63 | Car-Start | 300.00 | 0.45 | mid, 1684 |
| 64 | Car-Skid | 0.75 | 0.19 | mid, 1403 |
| 65 | Car-Pass | 1.67 | 0.43 | deep, 312 |
| 66 | Car-Crash | 2.02 | 0.06 | low, 480 |
| 67 | Siren | 300.00 | 4.70 | low, 938 |
| 68 | Train | 300.00 | 161.16 | deep, 343 |
| 69 | Jet | 300.00 | 6.36 | deep, 147 |
| 70 | Helicopter | 300.00 | 15.31 | deep, 346 |
| 71 | Starship Noise | 300.00 | 172.25 | bright, 2762 |
| 72 | Gun Shot | 0.53 | 0.02 | mid, 1016 |
| 73 | Gun Shot | 300.00 | 41.95 | mid, 1450 |
| 74 | Sine-Triangle-12000 | 0.48 | 0.02 | very bright, 6336 |
| 75 | Explosion | 1.89 | 0.04 | low, 671 |
| 76 | Dog | 0.44 | 0.15 | low, 682 |
| 77 | Horse Gallop | 300.00 | 203.71 | deep, 299 |
| 78 | Birds | 10.02 | 1.25 | bright, 3340 |
| 79 | Rain | 300.00 | 168.43 | bright, 2961 |
| 80 | Thunder | 3.46 | 1.38 | deep, 245 |
| 81 | Wave_Noise_White | 300.00 | 0.82 | low, 629 |
| 82 | Seashore | 12.18 | 1.62 | mid, 2122 |
| 83 | Stream | 300.00 | 272.26 | mid, 1073 |
| 84 | Bubbles | 300.00 | 227.69 | low, 574 |

### CM-64/32L

| Key | Sound | Length | Loudest at | Tone |
|---|---|---|---|---|
| 35 | Standard Kick 3 | 0.14 | 0.01 | deep, 89 |
| 36 | Standard Kick 3 | 0.14 | 0.01 | deep, 89 |
| 37 | Jazz Rim Shot | 0.17 | 0.00 | mid, 1534 |
| 38 | Standard Snare 1_v1 | 0.73 | 0.00 | deep, 397 |
| 39 | Hand Clap | 0.25 | 0.01 | mid, 2041 |
| 40 | Standard Snare 3 | 0.57 | 0.01 | mid, 1309 |
| 41 | Standard Tom 5 | 16.78 | 0.00 | deep, 183 |
| 42 | Hi-Hat Closed Hard | 0.20 | 0.01 | very bright, 10394 |
| 43 | Standard Tom 5 | 14.68 | 0.00 | deep, 183 |
| 44 | Hi-Hat Pedal | 0.10 | 0.02 | very bright, 9443 |
| 45 | Standard Tom 4 | 10.68 | 0.01 | deep, 147 |
| 46 | Hi-Hat Open | 10.63 | 0.02 | very bright, 6940 |
| 47 | Standard Tom 3 | 10.68 | 0.01 | deep, 147 |
| 48 | Standard Tom 2 | 6.71 | 0.01 | deep, 205 |
| 49 | Crash Cymbal | 3.98 | 0.06 | bright, 4873 |
| 50 | Standard Tom 1 | 6.71 | 0.01 | deep, 205 |
| 51 | Ride Cymbal | 4.15 | 0.00 | mid, 2453 |
| 54 | Tambourine | 0.99 | 0.01 | very bright, 8078 |
| 56 | Cowbell | 0.17 | 0.00 | mid, 1502 |
| 60 | Bongo Rim | 0.12 | 0.01 | mid, 1209 |
| 61 | Bongo Tone | 0.13 | 0.00 | low, 408 |
| 62 | Conga High Muted | 0.08 | 0.01 | low, 740 |
| 63 | Conga High Open | 0.23 | 0.01 | deep, 304 |
| 64 | Tumba Low | 0.15 | 0.02 | deep, 267 |
| 65 | Timbale Rim | 0.35 | 0.01 | mid, 1855 |
| 66 | Timbale Low | 0.34 | 0.01 | mid, 1044 |
| 67 | Agogo | 0.11 | 0.00 | very bright, 6609 |
| 68 | Agogo | 0.14 | 0.00 | bright, 4984 |
| 69 | Cabasa | 0.09 | 0.03 | very bright, 6675 |
| 70 | Maracas | 0.18 | 0.03 | very bright, 11019 |
| 71 | Whistle Short | 0.10 | 0.08 | mid, 2199 |
| 72 | Whistle Long | 0.38 | 0.27 | mid, 2169 |
| 73 | Vibra Slap | 1.20 | 0.11 | bright, 4286 |
| 75 | Claves | 0.06 | 0.00 | mid, 2236 |
| 76 | Laughing | 0.92 | 0.39 | mid, 1490 |
| 77 | Scream | 0.85 | 0.59 | mid, 1974 |
| 78 | Punch | 0.31 | 0.06 | deep, 388 |
| 79 | Heartbeat | 0.98 | 0.05 | deep, 172 |
| 80 | Foot Step | 0.16 | 0.00 | low, 410 |
| 81 | Foot Step | 0.15 | 0.00 | low, 421 |
| 82 | Applause | 300.00 | 182.34 | bright, 2694 |
| 83 | Door Creak | 0.93 | 0.11 | mid, 2486 |
| 84 | Door Slam | 0.46 | 0.06 | mid, 1165 |
| 85 | Scratch Pull | 0.24 | 0.07 | mid, 1682 |
| 86 | Windchimes | 300.00 | 254.85 | very bright, 6755 |
| 87 | Car-Start | 300.00 | 0.53 | mid, 1666 |
| 88 | Car-Skid | 0.75 | 0.19 | mid, 1403 |
| 89 | Car-Pass | 1.67 | 0.43 | deep, 312 |
| 90 | Car-Crash | 2.02 | 0.06 | low, 482 |
| 91 | Siren | 300.00 | 4.70 | low, 938 |
| 92 | Train | 300.00 | 161.16 | deep, 343 |
| 93 | Jet | 300.00 | 6.36 | deep, 147 |
| 94 | Helicopter | 300.00 | 15.31 | deep, 346 |
| 95 | Starship Noise | 300.00 | 205.00 | bright, 2762 |
| 96 | Gun Shot | 0.53 | 0.02 | mid, 1016 |
| 97 | Gun Shot | 300.00 | 41.95 | mid, 1450 |
| 98 | Sine-Triangle-12000 | 0.48 | 0.02 | very bright, 6206 |
| 99 | Explosion | 1.89 | 0.04 | low, 671 |
| 100 | Dog | 0.44 | 0.15 | low, 682 |
| 101 | Horse Gallop | 300.00 | 175.58 | deep, 295 |
| 102 | Birds | 10.04 | 0.14 | bright, 3322 |
| 103 | Rain | 300.00 | 168.43 | bright, 2961 |
| 104 | Thunder | 3.46 | 1.38 | deep, 245 |
| 105 | Wave_Noise_White | 300.00 | 0.82 | low, 629 |
| 106 | Seashore | 12.18 | 1.62 | mid, 2122 |
| 107 | Stream | 300.00 | 272.26 | mid, 1073 |
| 108 | Bubbles | 300.00 | 227.69 | low, 574 |
