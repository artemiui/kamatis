# kamatis

a pomodoro timer for the terminal. *kamatis* is tagalog for tomato.

![kamatis: a slant countdown, a month of finished focus sessions, and today's stats](screenshots/kamatis.png)

## run

```
go install github.com/artemiui/kamatis@latest
kamatis
```

or clone the repo and run `go build`. `go test ./...` runs the tests.

| flag      | default | meaning                         |
| --------- | ------- | ------------------------------- |
| `--focus` | 25      | minutes of focus                |
| `--short` | 5       | minutes of a short break        |
| `--long`  | 15      | minutes of a long break         |
| `--every` | 4       | focus sessions per long break   |

press `?` inside kamatis for every key. the bottom bar shows the keys for the panel you're in.

when a phase ends, kamatis rings the bell, shows a windows notification, and waits for `space` before it starts the next one. in windows terminal, the tab shows the countdown and a progress ring.

## themes

press `t` to pick one. monochrome is the default, and kamatis remembers your choice.

<table>
<tr>
<td align="center"><img src="screenshots/theme-catppuccin-mocha.png" alt="catppuccin mocha"><br>catppuccin mocha</td>
<td align="center"><img src="screenshots/theme-catppuccin-latte.png" alt="catppuccin latte"><br>catppuccin latte</td>
<td align="center"><img src="screenshots/theme-gruvbox.png" alt="gruvbox"><br>gruvbox</td>
</tr>
<tr>
<td align="center"><img src="screenshots/theme-gruvbox-light.png" alt="gruvbox light"><br>gruvbox light</td>
<td align="center"><img src="screenshots/theme-nord.png" alt="nord"><br>nord</td>
<td align="center"><img src="screenshots/theme-dracula.png" alt="dracula"><br>dracula</td>
</tr>
<tr>
<td align="center"><img src="screenshots/theme-tokyo-night.png" alt="tokyo night"><br>tokyo night</td>
<td align="center"><img src="screenshots/theme-rose-pine.png" alt="rosé pine"><br>rosé pine</td>
<td align="center"><img src="screenshots/theme-solarized-light.png" alt="solarized light"><br>solarized light</td>
</tr>
</table>

## data

kamatis keeps its files in `%AppData%\kamatis`:

- `sessions.jsonl` gets one line per finished focus session. skipped or reset sessions aren't recorded.
- `settings.json` remembers your theme and history view.

## credits

- kamatis started as an improvement on the [`pomodoro_timer` example](https://github.com/janestreet/bonsai_term_examples/tree/with-extensions/pomodoro_timer) in jane street's [bonsai_term_examples](https://github.com/janestreet/bonsai_term_examples). that example is built on [bonsai_term](https://github.com/janestreet/bonsai_term), jane street's library for building dynamic terminal apps with bonsai. bonsai_term needs oxcaml, which doesn't run on windows, so kamatis is written in go.
- [bubble tea](https://github.com/charmbracelet/bubbletea) and [lip gloss](https://github.com/charmbracelet/lipgloss) by charm.
- the countdown uses the slant font by glenn chappell, from [figlet](http://www.figlet.org).
- the screenshots use demo history.

mit license. see [LICENSE](LICENSE).
