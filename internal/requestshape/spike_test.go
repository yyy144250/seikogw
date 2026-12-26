package requestshape

import "testing"

func spikeShape(n int) *Shape {
	return &Shape{Version: Version, Total: n, Messages: n - 2, Other: 2}
}

func TestSpikeThresholds(t *testing.T) {
	const k = 1024
	for _, tt := range []struct {
		before, delta int
		want          bool
	}{
		{2, 16*k - 1, false},
		{32 * k, 16 * k, true},
		{32*k + 1, 16 * k, false},
		{256 * k, 64*k - 1, false},
		{256 * k, 64 * k, true},
	} {
		var q Sequence
		q.Observe(10, 1, spikeShape(tt.before))
		q.Observe(20, 1, spikeShape(tt.before+tt.delta))
		g := q.Report()
		if (g.Spike != nil) != tt.want || (g.Spikes == 1) != tt.want || g.Rise.Delta != tt.delta {
			t.Errorf("%+v: %+v", tt, g)
		}
	}
}

func TestSpikeFollowups(t *testing.T) {
	const base, delta = 10000, 20001
	const high = base + delta/2 + 1
	var q Sequence
	q.Observe(10, 1, &Shape{Version: Version, Total: base, Messages: base})
	q.Observe(20, 1, &Shape{Version: Version, Total: base + delta, Results: base + delta})
	want := Spike{
		Change: Change{Index: 2, Delta: delta, Part: "results", PartDelta: base + delta},
		Before: base, After: base + delta, State: SpikeUncertain,
	}
	check := func(seq Sequence) {
		t.Helper()
		for range 2 {
			if g := seq.Report(); g.Spikes != 1 || g.Spike == nil || *g.Spike != want {
				t.Fatalf("got %+v (%d jumps), want %+v", g.Spike, g.Spikes, want)
			}
		}
	}
	check(q)
	for i := 1; i <= 2; i++ {
		reverted := q
		reverted.Observe(20+10*int64(i), 1, spikeShape(high-1))
		want.Followups, want.Last, want.State = i, high-1, SpikeReverted
		check(reverted)
		q.Observe(20+10*int64(i), 1, spikeShape(high))
		want.Last, want.State = high, SpikeUncertain
		if i == 2 {
			want.State = SpikeSustained
		}
		check(q)
	}
}

func TestSpikeRanking(t *testing.T) {
	for _, tt := range []struct {
		totals []int // KiB
		index  int
		state  string
	}{
		{[]int{8, 24, 88}, 3, SpikeUncertain},
		{[]int{8, 24, 88, 88}, 2, SpikeSustained},
		{[]int{8, 24, 88, 88, 88}, 3, SpikeSustained},
		{[]int{8, 24, 40}, 2, SpikeUncertain},
		{[]int{8, 24, 40, 40, 40}, 2, SpikeSustained},
		{[]int{8, 88, 8, 24, 24, 24}, 4, SpikeSustained},
	} {
		var q Sequence
		for i, total := range tt.totals {
			q.Observe(int64(i+1)*10, 1, spikeShape(total<<10))
		}
		if g := q.Report(); g.Spikes != 2 || g.Spike == nil || g.Spike.Index != tt.index || g.Spike.State != tt.state {
			t.Errorf("%+v: got %+v (%d jumps)", tt, g.Spike, g.Spikes)
		}
	}
}

func TestSpikeGaps(t *testing.T) {
	low, high := spikeShape(10), spikeShape(100000)
	old := *high
	old.Version = 0
	for _, gap := range []struct {
		shape *Shape
		ms    float64
	}{
		{nil, 1},
		{&Shape{Total: 5, Other: 6}, 1},
		{&old, 1},
		{high, 0},
		{high, 10}, // A later start disqualifies the second follow-up.
	} {
		var q Sequence
		q.Observe(10, 1, low)
		q.Observe(20, 1, high)
		q.Observe(30, 1, high)
		q.Observe(40, gap.ms, gap.shape)
		if gap.ms == 10 && q.Report().Spike.State != SpikeSustained {
			t.Fatal(q.Report().Spike)
		}
		q.Observe(50, 1, high)
		q.Observe(60, 1, high)
		if g := q.Report(); g.Spikes != 1 || g.Spike == nil || g.Spike.State != SpikeUncertain || g.Spike.Followups != 1 {
			t.Errorf("%+v: %+v", gap, g.Spike)
		}
	}
	var prior Sequence
	prior.IncludePriorEnd(10)
	prior.Observe(10, 1, low)
	prior.Observe(20, 1, high)
	if g := prior.Report(); g.Spikes != 0 || g.Spike != nil {
		t.Fatal(g)
	}
	var legacy Sequence
	low.Version = 0
	legacy.Observe(10, 1, low)
	legacy.Observe(20, 1, &old)
	if g := legacy.Report(); g.Spikes != 0 || g.Spike != nil || g.Rise == nil || g.Compared != 1 {
		t.Fatal(g)
	}
}
