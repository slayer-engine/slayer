# Slayer model training corpus

This first shard pairs 12 visual descriptions with the authored jobs
in [The Caprica System](../../../doc/examples/system-book/half-portrait).
The assistant answer is a structured job spec for a source-controlled
set and camera. Film, renderer, print and shortcut settings come
from the original job. The export uses repository-relative paths for
set files. The runner chooses where to write the pictures.

| Split | Shots | Families |
| --- | ---: | --- |
| Train | 6 | Azure and Caprica |
| Validation | 3 | Binary and Amber |
| Test | 3 | Fresno, including the Caprica and Fresno pair |

Jobs using the same set file stay in one split. The examples all
depict the same fictional system. Training on these rows teaches
selection and configuration of existing scenes. New scene generation
will need targets that describe new objects, materials and lighting.

## Export and verify

Run from this directory with `jq`, Mike Farah `yq` v4 and a Slayer
binary from the same source revision. `SLAYER_BIN` can select the
binary. The starter corpus was assessed on Slayer `1570caa7d`.

```sh
sh export.sh > regenerated.jsonl
cmp caprica.jsonl regenerated.jsonl
sh assess.sh < caprica.jsonl
```

`caprica.json` records the prompt, split and source job for each
example. `caprica.jsonl` adds the extracted target, the render
archive's reference path and chat messages for supervised tuning.
Each example has one user turn and one assistant turn. To prepare the
three chat datasets for a trainer that expects `messages`:

```sh
mkdir -p tuning
for split in train valid test; do
  jq -c --arg split "$split" 'select(.split == $split) | {messages}' \
    caprica.jsonl > "tuning/$split.jsonl"
done
```

Train with the train split and use validation for tuning choices.
Reserve the test split for a final comparison with the base model.
Compare valid-job rate and render intent on the same prompts.

## Heard

`heard-candidates.json` pairs five Heard hero images with settings
from their archived screenplay. A moving shot may interpolate the
camera and lights at its specific frame. Replay those frames and
verify the extracted settings before adding these examples to the
training export. The candidate file includes no machine-specific
terrain paths and no image pixels.

Azure (03) and Fresno close-up (06) were replayed at the authored
1080×960 resolution on the assessed build. Both PNGs matched the
archived reference byte for byte. The other ten passed assessment
and have archived reference images.

## Find more pairs on disk

Run `ruby /path/to/slayer/contrib/local-model/corpus/discover.rb`
from the render archive root. It walks the PNGs and adjacent YAMLs
directly inside each `frames/` folder and writes one JSON record per
image. Paths are relative to the archive. The scanner accepts scene
sets, jobs and screenplays. Metadata such as source lists alone does
not identify a render recipe.

Start with `declared_output` records. Replay the matching job before
admitting it. A matching basename or a single adjacent scene is a
candidate. In folders with several plausible matches, inspect the
recipe and render logs for the camera, frame time and flags. A
screenplay may need a specific frame even when the YAML is known.
Keep revisions of the same shot in the same dataset split.

## Batch an archive export

From the render archive root, run the batch with an output directory.
Set `SLAYER_BIN` to a compatible renderer and `SLAYER_SHELF` to the
source shelf for jobs that need pinned datasets.

```sh
ARCHIVE_BATCH_OUT=/path/to/batch sh /path/to/slayer/contrib/local-model/corpus/batch-archive.sh
```

The batch includes jobs with a declared PNG output and prioritizes
adjacent candidates for Heard, Moon Lake, Golden Hour and Glass Hour.
It writes a disposition for each input. It derives prompts from job
metadata to teach job selection and parameter use. These prompts have
yet to be checked against the visual content of each image.

The assessment uses the original sets. Targets use logical
`archive/` and `slayer/` roots, which the assessment runner resolves.
The export keeps examples with the same source scene name or named
stage together by hashing that family into one split.

The final pass
retains one copy of identical answers and records unresolved conflicts
for curation. It writes trainer-ready `messages` rows to
`tuning/train.jsonl`, `tuning/valid.jsonl` and `tuning/test.jsonl`.
The reports stay beside those exports.

Archive recipes and their dependencies stay local. Review provenance
and replay evidence before building a public corpus from them.

## Export catalog IDs

`ruby catalog-targets.rb < training-input.json > catalog-training.json`
rewrites prepared jobs to use a `scene_id` with a short runtime
catalog. The catalog maps IDs to the authored scene definitions.
Each training prompt shows a small selection of catalog entries.
Held-out scene IDs are outside the training menus.

The [object edit fixture](../object-edits/README.md) uses a catalog
for objects in the current scene and resolves camera-relative moves.

## Held-out render folders

Set `training_eligible` to false in a folder's `provenance.json` to exclude
its images, recipes and descendants from training intake. Discovery emits
`training_excluded`; import and assessment check again so stale discovery
records cannot bypass the marker. A child true value cannot override a
parent false value. Malformed provenance fails closed. Keep consumed gate
families quarantined even when their saved renders are published for review.
