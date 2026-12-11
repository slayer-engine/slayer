#!/usr/bin/env python3
"""Measure peak RSS for a fresh, uninstrumented renderer (macOS or Linux).

Usage: python3 tools/paint-peak.py peak.json -- /absolute/path/to/slayer ...
Run the built binary directly, not a shell pipeline or go run. Child stdout,
stderr and exit status are preserved. Existing evidence is never overwritten.
"""

import json
import os
import sys
import time


def main(args):
    if len(args) < 3 or args[1] != "--":
        sys.exit(__doc__)
    if sys.platform not in ("darwin", "linux"):
        sys.exit("paint-peak: wait4 peak RSS units unknown on this platform")
    output, command = args[0], args[2:]
    if os.path.exists(output):
        sys.exit("paint-peak: output already exists: " + output)
    # Keeping all captured references alive for evidence would inflate the peak.
    child_env = os.environ.copy()
    child_env.pop("SLAYER_PAINT_EVIDENCE", None)
    start = time.monotonic_ns()
    pid = os.posix_spawnp(command[0], command, child_env)
    _, status, usage = os.wait4(pid, 0)
    elapsed = time.monotonic_ns() - start
    code = os.waitstatus_to_exitcode(status)
    record = {
        "command": command,
        "platform": sys.platform,
        "method": "wait4.ru_maxrss",
        "peak_rss_bytes": usage.ru_maxrss * (1 if sys.platform == "darwin" else 1024),
        "process_wall_ns": elapsed,
        "exit_code": code,
    }
    with open(output, "x", encoding="utf-8") as f:
        json.dump(record, f, indent=2)
        f.write("\n")
    return code if code >= 0 else 128 - code


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
