# keys

Counts how often I press each key on my Mac, and shows which keys and fingers do the most work. A lighter take on [KeyLens](https://github.com/etalli/262_KeyLens).

There are two parts sharing one SQLite database:

- **recorder**: runs in the background, listens for key presses and adds to each key's count.
- **viewer**: shows the results in the terminal, probably with Bubble Tea.

They're separate because the recorder has to keep running when no terminal is open.

# decisions

- **Go**, not Swift or TypeScript: I know it better than Swift, it needs no runtime like Node, and I don't want a menu bar item.
- **Totals only.** The order and time of key presses are never saved, because they would reveal messages and passwords.
- **Since the last reset is enough.** No history per day: I rarely change my keymap.
- **I map keys to fingers by hand**, from how I type. macOS only knows which key was pressed, not which finger pressed it.
- **Holding a key counts as one press.**
- **No remapping or layers** to handle. My keyboard doesn't use them.

# data

One row per key:

| column | |
| --- | --- |
| `key` | varchar |
| `finger` | foreign key to the finger table |
| `frequency` | number of presses since `last_reset` |
| `last_reset` | date |

# good to know

- macOS asks for permission to watch the keyboard. When run from a terminal, the permission belongs to the terminal app. If counts stay at zero, check that first.
- macOS can turn the key listener off without an error, for example after sleep. The recorder has to turn it back on. See [You don't need Xcode](https://www.serpentiel.me/posts/you-dont-need-xcode/).
- macOS hides password fields from key listeners, but passwords typed at a terminal prompt may still be counted.

# status

- [ ] count keys: a terminal program that counts presses and prints the totals on `ctrl+c`. No database yet. Done when typing in another app raises the counts and holding a key counts once.
- [ ] save counts: write the totals to SQLite. Not decided: how often to write, and where the database file lives.
- [ ] finger map: fill the finger table and assign each key by hand.
- [ ] viewer: show counts per key and per finger in the terminal.
- [ ] run at login: start the recorder in the background on macOS.
