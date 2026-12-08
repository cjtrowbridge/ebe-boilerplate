# Investigate a resource or latency problem

Start with the reported experience and a reproducible workload. Examples include a stalled scroll, slow first token, high idle CPU, a blurry large preview or a long install. Record revision, target, hardware, viewport, warm/cold state and input sequence. Choose a metric that can distinguish success for that complaint.

Account separately for shipped bytes, temporary work, decoded objects and retained/GPU memory. For rendering inspect frame-time tails and missed frames; for chat inspect time to first token and late output after Stop; for idle check allocations, timer wakes and writes. Compare like workloads, including an actual constrained device before drawing conclusions about its battery.

Eliminate work first: suspend hidden views, skip unchanged writes, precompute fixed assets or reduce update frequency. Add concurrency only for a measured bottleneck or blocking operation. Specify ownership, maximum outstanding work, ordering, stale results and interruption. Verify the user-visible result after changing cost. Keep the simpler version once acceptance and budgets are met. Record unavailable measurements explicitly.
