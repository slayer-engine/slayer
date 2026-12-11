# Local gadget authoring, editing and repair

The opt-in gadget workflows use the same Qwen3.5-4B BF16 base and blend-95
adapter as the local human editor. For gadget requests the human decline
readout is disabled. The model proposes typed actions. Ruby checks allowed
fields, IDs and coordinates, and Slayer loads the resulting YAML with its
sidecar libraries. The current tests cover visual exhibits built from stock
templates, with a separate exact-target verifier for each task.

| Capability | Selected protocol | Independent result |
|---|---|---|
| Change a named authored exhibit | Unique scene-bound recipe selector | 18/18 rotary turns versus 16/18 |
| Place new instances in an authored exhibit | Stock placement with signed absolute coordinates | 18/18 drag V8 and coupled turboprop turns, six complete sequences |
| Author a new two-part display | Worked example or compact grounded map | 10/10 for each format on separate confirmation families, with 17% fewer tokens on eight matched builds in the compact format |
| Edit an accepted two-part display | Carry the accepted state forward | 18/18 turns, six complete sequences |
| Repair a draft | Recompose, then check for exactly one allowed field change | 10/10, including six repairs, two no-changes and two declines |

These are fixture-scoped results. An interactive composition reports its
structural verdict separately from request meaning. The bundle contains
source, fixtures and the qualified asset digests. Using the local command
requires separately supplied native runtime files and weights.

## Create a two-part display

Build the reader with `game lane tests -- game build gadget-readscene`.
Run `game lane gpu -- game run gadget-compose-one` from a clean checkout
and pass one JSON object on stdin:

```json
{
  "backend": "/absolute/runtime/noop-generate",
  "model": "/absolute/models/Qwen3.5-4B",
  "adapter": "/absolute/adapters/blend-95/adapter",
  "validator": "/absolute/checkout/bin/gadget-readscene",
  "output": "/absolute/new-output-directory",
  "request": "Make a cutaway display named dock-samples with a sealed-filter named filter at [-0.18,0,0] and a surface-condenser named condenser at [0.18,0,0]."
}
```

Use the qualified `noop-generate` executable with its native resource
bundles alongside it. The [composition profile](composition-profile.json)
pins the exact executable, model, adapter and stock libraries.
The command accepts those files at any absolute path and records their
SHA-256 identities and the supplied reader in `input-lock.json`.

The default `grounded-map` reply accepts exactly two instances of
`planetary-stage`, `sealed-filter` or `surface-condenser` per display.
Set `"protocol": "worked-example"` to request the full reply format.
A compiled response writes the set, assembly and relative libraries in
`artifacts/` inside the new output directory. A no-change response has
no scene files.

The receipt preserves the raw reply and parsed action.
It records `meaning: unverified` and `rendered: false`. Review the output
before drawing it.

The archived invocation with `data_root`, `validator`, `output` and
`request` still works with the original qualified run folder and validator.

## Benchmarks and replay

This development fixture uses the gearbox and inline-piston display scenes
from Slayer RC `d2c1daa73`. Four profiles ask for a named exhibit's
recipe binding, one numeric translation and an unrelated question.
Only accepted state carries forward. The development split excludes the rotary
family. Artifacts from this initial development run
carry no training eligibility.

Use Game's tests lane to build the `gadget-readscene` target. It reads a scene
through Slayer's actual set loader using the original source path for
sidecars. The Ruby runner validates only the three frozen in-repo source
scenes and deliberately supports their existing inline exhibit stanzas.

The historical gates use shared run receipts and original authored scene
revisions. Use a development road checkout with that history to reproduce
them. Previously consumed family manifests remain excluded from training
and future selection.

Use `game lane gpu -- game run gadget-transfer` from a clean committed
checkout. Stdin takes one JSON object with absolute `data_root`, `output`
and `validator` paths. The new output directory holds the input locks,
per-wave native requests and raw replies, exact-state verdicts and accepted
scene snapshots. Pass the original source path as the loader origin when
reusing a snapshot.

Inference uses the pinned blend-95 adapter with the
human decline readout disabled. The first run establishes a baseline for
existing exhibit edits. Constructing new gadget assemblies and drawing
model-edited scenes require separate qualification.

## Development results

The optional stdin `protocol` is `baseline`, `recipe-keys`, `view-label`,
`view-or-recipe`, or `single-selector`. Only the last reached all 12
development turns and all four complete sequences. It maps the union
of exact recipe-ID matches and exact view-label matches and requires
one result. It records the model action and canonical action separately.

Audit a completed run through `game lane tests -- game run
gadget-transfer-audit` with absolute `run` and `validator` paths on
stdin. The audit reconstructs every reached prompt from accepted
state, reads the resulting scenes through Slayer, independently
calculates the target and verifies saved snapshots and blocked turns.

These four development profiles informed selection. The rotary family has
a separate transfer gate. New assemblies have separate tests below.

## Rotary transfer

The one-use rotary fixture uses six new sequences on the authored Mazda
13B and 20B exhibits. It renames recipe IDs and updates only their matching
placement references. Both arms use the same model and adapter. The
reference expects exact recipe IDs. The selector uses the previously
selected unique scene-bound resolution protocol.

Freeze a new fixture with `gadget-rotary-transfer` in the tests or mutants
lane. Pass absolute `data_root`, `gate`, and `validator` paths on stdin.
Add an absolute `output` path and run the same command in the GPU lane to
consume the manifest once and evaluate both arms. Audit each resulting
arm with `gadget-transfer-audit`. The shared hash claim and run receipts
exclude the figures and manifest from training and repeat evaluation.

The first rotary run passed 18/18 planned turns with the selector
compared with 16/18 for the reference. One reference failure had a
matched repair, one blocked follow-up became reachable, and sixteen
matched successes were preserved. This result covers edited displays
in one held-out family with two authored source scenes. The complete
receipts live under `$MLX_DATA_ROOT/runs/qwen35-gadget-rotary.20261130-a`.

## Place new instances from authored exhibits

The `stock-exhibit` protocol adds placements using an existing scene recipe.
The one-use authored-stock gate on the drag V8 and coupled turboprop passed
18/18 exact turns and all six three-turn sequences. It covered more than one
addition, a later move with prior placements preserved, and questions that
leave the scene unchanged.

Its independent check replayed all 18 raw replies and verified 51 input
hashes. The earlier marine test missed one placement
and reached 15/18 turns. These results cover placements on the named authored
scenes and use the original blend-95 weights.

The frozen records are `gates/qwen35-gadget-authored-stock.20261130-a` and
`runs/qwen35-gadget-authored-stock-confirmation.20261130-a` under the shared
MLX root. `authored-stock-gate.rb` preflights the exact release sidecars and
owns the one-use family verdict. Replay a new run's raw responses with
`audit.rb` before asking the gate for its grouped verdict. The consumed
manifest remains excluded from training and future selection.

## Compose two stock templates

Pass an absolute `data_root`, `output` and `validator` to `compose.rb`
on stdin in Game's GPU lane. The optional `dataset` selects the original
six cases (`development`) or the paired 12 cases
(`checkpoint-comparison`). Set `protocol` to `worked-example`
to show how display names, part IDs and template IDs map to separate fields.
The default benchmark prompt is `baseline`.

The runner saves the exact raw response,
compiles each exact accepted proposal with Slayer, and stores the assembly
alongside its set. Run `compose-audit.rb` with `run` and `validator` in
a CPU lane to replay the result.

The whole-family fixture pairs radial linkage and opposed-piston templates.
It requires a candidate with at least ten of twelve development requests
correct, at least one paired repair, and every prior success preserved across
both open sets. Pass `output` and `validator` to `compose-confirm.rb` in
a CPU lane for reference compilation alone.

To freeze a candidate, pass
`data_root`, `gate`, `validator`, `candidate`, and `retention`.
The last two paths name audited development runs that used the same candidate
prompt and adapter. Supply `adapter_trial` only for a changed checkpoint.

In the GPU lane, pass `data_root`, `gate`, `output`, and `validator`
to consume the frozen confirmation and compare both arms. Run
`compose-audit.rb` on each arm before invoking `compose-confirm.rb` with
`audit` set to the paired output and with `data_root` and `gate`.

The gate requires all ten candidate requests accepted with a paired repair
and zero regressions. The shared manifest-hash claim keeps those families'
evaluation requests out of training and rejects another run of the same gate.

### Compact composition replies

Use `protocol: grounded-map` for the qualified compact two-template
response format. It preserves explicit IDs. When the model adds a role word
to a part ID, the resolver uses a matching label next to the requested
template only if there is one candidate. The receipt retains the raw reply
and the resolved action.

The worked-example and grounded-map prompts each met 10/10 exact requests
across airflow-throttle and injection-nozzle families. The eight common
accepted assemblies used 612 generated tokens in the full format and 508 in
the compact format. The qualified comparison uses the same base and adapter
in both arms. The fixture's default prompt remains `baseline`.

`compose-grounding-replay.rb` checks the ungrounded `part-map` archive
without new inference. Give it absolute `run`, `output`, and `validator`
paths. Freeze the compact gate using `compose-efficiency-confirm.rb`
with absolute `data_root`, `gate`, and `validator` paths. Add `output`
to consume it in the GPU lane. Audit each arm before passing
`data_root`, `gate`, and `audit` to the same script.

## Edit an accepted generated assembly

`compose-edits.rb` accepts absolute `data_root`, `output`, and
`validator` paths on stdin in Game's GPU lane. The development fixture
starts from four byte-checked assemblies made by the audited worked-example
run. Each sequence can translate one named part, switch the view, or keep the
current state. The next turn sees the actual accepted positions and view.
A rejected turn blocks its follow-ups.

The editor accepts generated canonical sidecars and set files in this fixture.
It writes each accepted snapshot into the run directory. It preserves the other
file byte for byte when the edit affects only the scene or only the assembly.

The audit reruns the exact target comparison, checks native model replies and
validates the set and assembly together using Slayer. Give
`compose-edits-audit.rb` the absolute `data_root`, `run`, and `validator`
paths on stdin in a CPU lane.

Freeze the stateful confirmation in a CPU lane with
`compose-edits-confirm.rb` and absolute `data_root`, `gate`, and
`validator` paths. This compiles the six authored starting assemblies
and all 18 expected edits without inference. The two families are service
pumps and electrical cutaways.

Add `output` and run in the GPU lane to
claim the manifest and test the frozen editor once. Run the edit audit,
then pass `audit` and `gate` to the confirmation script to group the
independent result by family. Qualification requires all 18 turns exact
and all six sequences complete.

## Repair one field in a draft

Use `compose-repair.rb` to run the open comparison with absolute
`data_root`, `output`, and `validator` paths in Game's GPU lane.
Run `compose-repair-audit.rb` with `data_root`, `run`, and
`validator` in a CPU lane. The direct patch prompt passed 3/10.
The full recomposition prompt passed 10/10.

`compose-repair-diff.rb` takes the audited open `run`, a new `output`,
and the `validator`. It applies a change only when exactly one allowed
field edit reaches the proposed state. An already-satisfied draft returns
an empty patch. The open replay preserved both no-change drafts and
repaired all eight flawed drafts.

`compose-repair-confirm.rb` freezes a new gate with `data_root`,
`gate`, and `validator`. Add `output` to consume it in the GPU lane
and use `compose-repair-confirm-audit.rb` afterward.

The gate passed all ten cases across two new synthetic visual template families. It
made six repairs and two no-changes, and declined both the compound
and ambiguous drafts. This fixture evaluates bounded repairs with a
supplied request and an exact target state.
