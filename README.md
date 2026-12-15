# gossipquilt

Converge membership after temporary isolation.

Merge observations using a total order over incarnation, heartbeat and status. An immutable version floor blocks replay after tombstones are collected. A local logical clock advances silence through suspect and dead states. Only a strictly newer observation can reset that clock.

## Run the checks

Use Go 1.23 or newer with a C compiler for the race detector. From the repository root run the same checks as CI.

```sh
bash verify.sh
```

## Executable example

[Source](engine.go) · [Full test suite](engine_test.go) · [Design decision](docs/design.md)

Simulate a partition, merge updates in different orders and replay stale membership after collection. The following example is the full contents of `engine_test.go`.

```go
package engine

import "testing"

func TestPartition(t *testing.T) {
	a, b := New(), New()
	x := Record{"x", 1, 1, Alive}
	a.Merge([]Record{x})
	b.Merge([]Record{x})
	for i := 0; i < 7; i++ {
		a.Tick()
	}
	b.Merge([]Record{{"x", 2, 0, Alive}})
	b.Merge(a.Digest())
	a.Merge(b.Digest())
	if a.Digest()[0] != b.Digest()[0] || a.Digest()[0].State != Alive {
		t.Fatal(a, b)
	}
}
func TestNoResurrection(t *testing.T) {
	p := New()
	r := []Record{{"a", 1, 1, Alive}}
	p.Merge(r)
	for i := 0; i < 12; i++ {
		p.Merge(r)
		p.Tick()
	}
	p.Merge(r)
	if len(p.Digest()) != 0 {
		t.Fatal(p)
	}
	p.Merge([]Record{{"a", 1, 2, Alive}})
	if len(p.Digest()) != 1 {
		t.Fatal(p)
	}
}
func TestMergeOrder(t *testing.T) {
	r := []Record{{"a", 1, 1, Dead}, {"a", 1, 1, Alive}, {"a", 1, 2, Suspect}, {"a", 1, 2, Dead}}
	for i := range r {
		p := New()
		p.Merge(r[i:])
		p.Merge(r[:i])
		if p.Digest()[0] != r[3] {
			t.Fatal(i)
		}
	}
}
```

## Limits

A deterministic membership simulator with explicit message exchange. Callers serialize mutations on each peer. The floor map retains one entry per retired name. Failure suspicion cannot distinguish a partition from a crash.

## Further work

Tune suspicion by RTT. See [contribution notes](CONTRIBUTING.md) and [license](LICENSE).
