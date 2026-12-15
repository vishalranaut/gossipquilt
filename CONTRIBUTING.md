# Contributing

Run `bash verify.sh` before proposing changes. Include a minimal reproducer for each behavioral fix. Update [engine_test.go](engine_test.go) and describe the effect on memory use and running time.

A deterministic membership simulator with explicit message exchange. Callers serialize mutations on each peer. The floor map retains one entry per retired name. Failure suspicion cannot distinguish a partition from a crash.
