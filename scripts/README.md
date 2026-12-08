# Development entry points

| Run from the fork root | Purpose |
| --- | --- |
| `python3 scripts/build.py` | Preflight, build, verify and write a per-target JSON report under `reports/build/`. Results live under `releases/{goos}/{goarch}/app/`. |
| `python3 scripts/run_artifact.py --fresh` | Build once and launch the host app on success. The first F5 configuration uses this path. |
| `python3 scripts/run_artifact.py --list` | Inspect already built artifacts. |
| `python3 scripts/serve_web.py` | Serve a built WASM app on a temporary loopback port with its Go runtime. |
| `python3 -m unittest discover -s scripts` | Check failure reporting and fresh-launch behavior without a compiler. |
| `python3 -m unittest discover -s examples/courier` | Verify generated identity, collision handling, poster and sheet. |

Use Python 3.10+ (`python` in a Windows shell). The build driver calls the Android helper automatically when the fork meets the [Android prerequisites](../docs/android.md). The orchestrator delegates to the same driver. Pipeline bootstrap scripts concern the optional governance example.
