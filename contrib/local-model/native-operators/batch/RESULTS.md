# Batched evaluation: completed scoped benchmark

The same frozen Qwen3.5-4B/blend-95/definition-decline operator passes all
96 open responses at capacities 2, 4 and 8. Capacity 8 changes 92 feature
hashes and moves the head score by up to 0.00237. This is output parity,
not exact hidden-state parity. Keep feature fitting serial, and require a
fresh behavioral gate before broader runtime adoption.

The subsequent frozen ABBA benchmark covers both fixed halves of the entire
96-case corpus, with two full passes per mode. All 384 measured responses
and 36 actual warmup responses match. Sum of native measured wall time is
534.655 seconds serial versus 189.187 seconds at capacity 8: 64.615 percent
lower, about 2.83 times the measured throughput. Per complete corpus pass,
that is 267.328 versus 94.594 seconds.

These timers start after one real positive tensor warmup. They exclude model
load, projection setup, hash verification, lane waiting, warmup and Slayer.
Each mode has four 48-case samples.

The first half's serial samples vary
from 230.961 to 161.056 seconds; all samples are retained. This is descriptive
local throughput evidence, not statistical significance, steady-state tokens
per second or an interactive-latency result. Process peaks are approximately
12.445 GB serial and 14.528 GB batched. No memory or weight-size saving occurs.

The original four-capacity invocation failed its 300-second watchdog after
a complete 96-case canonical arm and only 12 partial capacity-2 records.
Those partial records do not qualify. A rebuilt-binary identity guard also
refused before inference. Both failures remain preserved. The split trials
use the original exact frozen executable; the warmup port is a new committed
component and every benchmark output is checked again.

Source lives on `feat/slayer-local-batch-eval`, with frozen benchmark code
at `46eb5c755edb6f2803b6c3df2a67ffb0fc6e79b0`. Source, binaries, inputs,
weights and protocols were committed/frozen before the corresponding calls.

The preservation review branch stays at `331f60bbb`; neither is merged or
released. Model/adapter/head files and shared aliases are unchanged. No new
training or fresh gate was used. Broader scene authoring, context length and
new-profile batch behavior remain unqualified.

Next: lock a genuinely unused source-profile parity gate before adopting
batching in evaluation tooling. Preserve exact tokens/actions and actual
accepted state. Keep the existing public caller and serial feature exporter
as references. Test compaction of finished lanes or a definition-conditioned
earlier head only as separate source-frozen experiments.
