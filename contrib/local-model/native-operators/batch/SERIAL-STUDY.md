# Serial readout comparison after withdrawing batching

Keep the original base, blend-95 adapter, exact definition and decoder.
Compare the original ridge-10 head with the already-fitted ridge-0.01 head.
Both retain their original thresholds. Their historical fit and all model
inputs are pinned. No new coefficient, prompt or operand correction is used.

Selection of ridge 0.01 uses the existing training-feature routing results:
zero errors among 600 labels versus eight for ridge 10, with both preserving
the old 96 open routing checks. This is training selection, not validation.
Actual generation may still fail after a correct routing decision.

Run both profiles on all 600 training and 96 open cases, serially, in chunks
of 32. Preserve every output and use the approved target-state-v2 verifier.
An execution failure fails the invocation; a semantic failure remains in
the full denominator. No retry, repair or training intake occurs. The
existing candidate invocation was frozen before adding the parent option;
retain both source commits and compare the actual request bytes.

Supply absolute paths to the historical reference descriptor and a new run:

```json
{"reference":"/absolute/two-control-batch-adoption-v1.json","output":"/absolute/new-serial-run","profile":"parent"}
```

Use `game lane gpu -- game run native-local-serial-candidate`. Profile may be
`parent` or `candidate`; omitting it retains the first candidate invocation.
The descriptor supplies historical identities, not current batch approval.
Capacity is fixed to one and the public action caller stays unchanged.

Compare full case IDs, source states, contracts and prompts before reporting
paired wins or regressions. A selected failure-only control cannot stand in
for full parent accuracy. The candidate run's old `model_or_alias_changed`
field refers to base/adapter/alias; its task head intentionally differs and
is explicitly identified. Later receipts separate those concepts.

Even an improvement on these reused rows does not authorize promotion.

Freeze an unused failure-focused confirmation with the candidate fixed,
include signed negative edits, factor-versus-result distinctions, absolute
setters, unrelated questions and satisfied targets, and keep actual state
between turns. Require every planned candidate turn and preserve all parent
failures. Consume and quarantine the complete set after one attempt. Do not
tune on that confirmation or describe source variants as unseen scene families.

After both runs complete, send absolute `reference`, `parent`, `candidate`
and new `output` paths on stdin to `game run native-local-serial-compare`.
The comparison rebuilds every prompt from the pinned fixture, checks each
native process and head identity, then independently scores the raw
responses.

The receipt includes separate denominators, fixed or regressed
case IDs, feature hashes that differ, and token differences on rows that
both heads sent to generation. The `native-local-serial-compare-audit` run
takes `reference` and `run` paths and checks the first completed chunk
plus altered copies of its evidence.

## Confirmation design

Use 12 source profiles split evenly across two turn orders. Each profile
contains five turns. The first two request a signed negative shoulder add
and multiplication of the current hip value by an explicit factor. Alternate
their order so the parent can be tested on both operations at the first turn.

Then ask for an absolute target, ask for that same target again with different
wording, and ask an unrelated question that uses body terminology. Use
distinct source pairs and phrasing. Include factors on both sides of one and
source values different from their factors, with every expected action
strictly inside the existing bounds. Select fixtures independently of any
candidate output.

Freeze the prompts, contracts, source controls and full input identity
before inference. Check for exact request and source-pair duplicates against
the recorded training, open and consumed profiles. Keep the profile and
its paraphrases together whenever describing data eligibility.

Execute each arm serially and keep each profile's own accepted state. A
failure blocks the profile's remaining turns for that arm. Record the full
60-turn denominator for each arm, including failed and blocked turns.

Report head-to-head fixes only where both arms actually saw the same source
and request. Accept a candidate for further qualification only when it
passes all 60 turns and regresses on none of the comparable turns. A tie
can establish retention and supplies no evidence of better accuracy on this
gate. Keep output application and wider scene qualification separate.

Use this confirmation after a complete paired replay that retains all open
cases, improves at least one training case, and loses no previously correct
replay case. A prompt or weight change after freezing the attempt requires a
newly authored gate. Preserve the raw replies and consume the full manifest
on the first inference attempt.

Author the fixture with `game run native-local-serial-create-gate` using the
absolute `reference` and a new `output` directory. The fixed recipe checks
all intended states and saves the exact-duplicate check alongside the
manifest.

After the paired comparison meets its entry criteria, send
absolute `comparison`, `gate`, and new `output` directories to
`game lane gpu -- game run native-local-serial-confirm`. The comparison
directory contains its completed receipt. The attempt writes its exclusive
consumption marker before the first native request.

A shared claim keyed by
the manifest hash also prevents replay through a copied directory. Later
fixture authors check the registered consumed manifests for duplicates.
The runner preserves a blocked turn for each subsequent request after a
profile fails.

After the gate writes its completion receipt, pass its absolute `run` path
on stdin to `game run native-local-serial-confirm-verify`. The verifier
reconstructs each prompt from that arm's last accepted state and checks
the saved native reply. It also verifies that blocked turns generated no
requests. Its independent replay receipt records file hashes and the
number of native responses checked.
