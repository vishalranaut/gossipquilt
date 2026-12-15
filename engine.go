package engine

import "sort"

type State uint8

const (
	Alive State = iota
	Suspect
	Dead
)

type Record struct {
	Name        string
	Epoch, Beat uint64
	State       State
}

func newer(a, b Record) bool {
	if a.Epoch != b.Epoch {
		return a.Epoch > b.Epoch
	}
	if a.Beat != b.Beat {
		return a.Beat > b.Beat
	}
	return a.State > b.State
}

type Peer struct {
	clock       uint64
	seen        map[string]uint64
	live, floor map[string]Record
}

func New() *Peer { return &Peer{0, map[string]uint64{}, map[string]Record{}, map[string]Record{}} }
func (p *Peer) Merge(batch []Record) {
	for _, r := range batch {
		if r.Name == "" || r.State > Dead {
			continue
		}
		if v, ok := p.floor[r.Name]; ok && !newer(r, v) {
			continue
		}
		if v, ok := p.live[r.Name]; ok && !newer(r, v) {
			continue
		}
		p.live[r.Name] = r
		p.seen[r.Name] = p.clock
		delete(p.floor, r.Name)
	}
}
func (p *Peer) Tick() {
	p.clock++
	for k, r := range p.live {
		elapsed := p.clock - p.seen[k]
		if r.State == Alive && elapsed >= 3 {
			r.State = Suspect
			p.live[k] = r
		}
		if r.State == Suspect && elapsed >= 6 {
			r.State = Dead
			p.live[k] = r
		}
		if r.State == Dead && elapsed >= 12 {
			p.floor[k] = r
			delete(p.live, k)
			delete(p.seen, k)
		}
	}
}
func (p *Peer) Digest() []Record {
	var out []Record
	for _, v := range p.live {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
