# Source-state caller code

This is the maintained source for the two-control action caller. It is installed into a new shared deployment directory with model/operator proofs and a source hash lock. Do not develop in a run-folder copy. The launcher respects the caller's Game configuration and never selects an agent home.

The original public caller failed after inference because its strict JSON hash subclass was also used as the mutable state copy. The source boundary now validates duplicate keys, then copies validated controls into an ordinary hash. The regression exercises build-to-reply using the actual strict-wire type; separate request and reply tests had missed it. The failed call remains in its original run, and no model result was promoted from it.

A caller validates shape, fields, arithmetic and pilot bounds; it returns a proposal and records proposed controls. It does not independently verify the meaning of a new request, apply a Slayer scene, assess, render or accept training data. A readout empty object is distinct from model EOS. A fixture with a trusted request contract may verify and carry actual accepted state to the next turn.
