# keys

Counts how often I press each key on my Mac, and shows which keys and fingers do the most work.

the program counts keypress frequency, relate that to a finger, and save the frequency in a local sqlite database

## screenshots

`keys view`, with sample data:

![presses per finger](docs/fingers.png)

![presses per key](docs/keys.png)


## tech stack

| part | tech |
| --- | --- |
| key counter | cgo with the macOS APIs |
| db | local SQLite |
| backend | Go |
| interface | Go, with Bubble Tea and Lip Gloss |
