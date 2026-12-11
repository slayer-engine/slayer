# Slayer pre-flight and test-slay

Slayer resolves settings at its command boundary. Environment values,
including explicit empty values, take precedence over Puzzlemouth config.

The door receives the resulting values with their sources. The render
root defaults to the parent of a conventional renders cache when that
parent has a frames directory. Otherwise it defaults to the draw path's
working-directory out folder. Pre-flight checks the resolved directory
without creating it. Normal draw uses that shared root when found and keeps its existing out
placement otherwise.

Pre-flight checks in display order. Directory and device probes sit behind
interfaces. A write probe creates a unique file, closes it and removes it.
The shelf probe opens and reads the directory. Sets references are checked
as pinned repository names and are never fetched. GPU availability is
reported separately from the setting results.

Test-slay uses the same cache and render-root checks and the normal still
runner. It uses the checkout's clay-ball set when present or the same YAML
embedded in the binary. Each invocation owns a fresh output directory, so
an old image cannot satisfy the check. The still runner validates linear
RGB before publishing the image. It selects Metal when available and CPU
otherwise, and reports elapsed time and where the picture landed.

Slash owns terminal styling and Charmtone theme selection. Its builtins
invoke the checkout's Slayer binary and forward its output and status.
