# Release checks

From a clean Slayer checkout, run:

```sh
game run ship-ready
```

This checks the commit at HEAD. Set `GAME` to select a different Game
executable. A failed required stage produces exit status 1.

1. The tree checks run Game coverage, signature generation and sweep.
   The summary reports lint and Shuriken counts without making them
   failure gates. If a package reaches the Go test timeout without a failed
   assertion, it is marked `slow` and its later tests remain unrun.
2. Workflow checks run actionlint on Slayer's workflows and shellcheck on
   the script itself.

## Ferruccio

Ferruccio's disk image, its workflow and its image checker moved to the
ferruccio repository, which has its own release checks. Slayer's release
does not build, check or dispatch them, so a Slayer tag no longer waits
on a disk image.

## Results

Read `bin/ship-ready/<time>/summary.txt` and the logs beside it. Signature
generation can update `.game5/metrics/analysis.md` in the original
checkout.
