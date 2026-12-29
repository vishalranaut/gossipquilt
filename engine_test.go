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

func TestDuplicateHeartbeatDoesNotResetClock(t *testing.T) {
	p := New()
	beat := []Record{{"x", 1, 1, Alive}}
	for i, want := range []State{Alive, Alive, Suspect, Suspect, Suspect, Dead} {
		p.Merge(beat)
		p.Tick()
		if got := p.Digest(); len(got) != 1 || got[0].State != want {
			t.Fatalf("tick %d: got %v, want state %v", i+1, got, want)
		}
	}
}
