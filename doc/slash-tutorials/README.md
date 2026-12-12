# Slash terminal tutorials

[Slash](https://github.com/slayer-engine/slash) is the shell. It opens a
Slayer checkout and uses that checkout's `bin/slayer` for rendering.
Start in the [configured Slayer checkout](../building.md), with Slash in
a sibling directory named `slash`.

```sh
game build slayer
(cd ../slash && game build slash)
export PATH="$PWD/../slash/bin:$PATH"
export SLAYER_CHECKOUT="$PWD"
```

The recordings show the older `bin/slash` path. Use `slash` in the shell
with the path above. For previews, choose a terminal font with sextants.

## 1. Open Slash and preview a scene

![Slash starts in its checkout and orbits voxel lettering in a sextant preview.](media/01-slash.gif)

1. Run `slash`. The banner shows the checkout, its Git remotes, and whether incoming checks can run.
2. Type `help slash` for the workflow commands. Use <kbd>Tab</kbd> to complete a command or path.
3. Run `preview doc/slash-tutorials/console.set.yaml`. This is a [small still life with voxel lettering](console.set.yaml).
4. Press <kbd>W</kbd>, <kbd>A</kbd>, <kbd>S</kbd>, or <kbd>D</kbd> to orbit the still camera's aim point. Press <kbd>R</kbd> to reset and <kbd>Q</kbd> to go back to Slash.

The console preview uses sextants and writes no PNG. Use `render FILE`
for a queued preview or `final FILE` for a queued render at the authored
quality.

## 2. Start a Rash session

![Rash opens a planetary gearbox, lists its cameras, and previews the working set.](media/02-rash.gif)

1. Run `slash rash` from your regular shell, or type `rash` at the Slash prompt. A new session starts with a blank prompt for your scene.
2. Try `gadget catalog` to see authored specimens. Enter `planetary gearbox` to open the example. The recording passes that same brief at launch with `slash rash planetary gearbox`. The stock specimen works without a model.
3. Use `status` to find the working set and current camera. Type `cameras` to list camera names, then `camera NAME` to switch to one.
4. Type `show` to open the working set in the sextant viewer. Press <kbd>Q</kbd> to return to the Rash conversation.

To start from your own set, use `refine FILE`. Ask for one change at a
time and use `undo`, `redo`, or `log` to inspect the edit history.
Plain-language scene generation uses the configured provider. [Rash and Slash workflow](../slash-render-workflow.md)

## 3. Inspect and test code

![Slash lists code symbols and tests, then reports type coverage using a Slash script.](media/03-code.gif)

Enter `code` for the command list. Package arguments are relative to
the Slayer checkout, such as `render/progress`.

```sh
code symbols render/progress
code tests render/progress
code test render/progress TestABandKeepsWhatItWasMadeOf
code test render/progress Due
code cover render/progress Band --out progress.cover
code mutate render/progress Meter.Rows --bench --workers 1
```

`code test` accepts a literal test or subtest name, a function, a method,
or a type. Slash uses collected Game reach when available and direct
source references as candidates otherwise. Function and type selection
reports fresh statement coverage of the target. Use `code collect PACKAGE`
when you need per-test reach. Collection runs each test separately.

To repeat a sequence, save the commands in a file and run
`slash script FILE` from your regular shell. Try the
[recorded example](inspect.slash) with `slash script doc/slash-tutorials/inspect.slash`.
It reads the [saved Go profile](progress.cover) from a real
`render/progress` test run.

Use `code cover` without `--from` to measure current code. The throbber
shows quiet waits for interactive commands. A failed test or pipeline
stops the script. [Code command guide](../slash-code.md)

## 4. Find a constructor in Taxa

![Taxa finds an orca by name, shows its options, and prints its set stanza.](media/04-taxa.gif)

1. At the Slash prompt, type `taxa search orca`. A result is identified by its path through the taxonomy.
2. Run `taxa orca --help` to inspect parameters. You can also pass the full path printed by search when a name is ambiguous.
3. Run `taxa orca --seed 7 --pose spy-hop > orca.set.yaml` to save a reusable set stanza. Choose a different seed to vary the specimen.
4. Type `taxa` to enter the browser. Use `ls` and `cd` to explore, and use `cd` followed by `cd ..` to leave.

## Re-record the GIFs

The VHS tapes use the original checkout layout. To record them with
separate checkouts, use a copy of each tape and replace `bin/slash` with
`slash` in its commands. Keep the environment above and run VHS from
the Slayer root. The tapes expect Bash, Iosevka Term and VHS 0.12 or later.
The Code recording reads the saved test profile.
[VHS documentation](https://github.com/charmbracelet/vhs)
