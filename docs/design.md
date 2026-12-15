# Discovery

## Goal

Converge membership after temporary isolation.

## Decision

Merge observations using a total order over incarnation, heartbeat and status. An immutable version floor blocks replay after tombstones are collected. A local logical clock advances silence through suspect and dead states. Only a strictly newer observation can reset that clock.

## Constraints

A deterministic membership simulator with explicit message exchange. Callers serialize mutations on each peer. The floor map retains one entry per retired name. Failure suspicion cannot distinguish a partition from a crash.

## Verification

Simulate a partition, merge updates in different orders and replay stale membership after collection. Run [the checks](../engine_test.go) with `bash verify.sh`. The optional `bash benchmark.sh` measures the full verification cycle, including tool startup and compilation where applicable.
