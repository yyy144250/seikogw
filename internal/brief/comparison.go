package brief

import (
	"fmt"

	"github.com/yyy144250/seikogw/internal/metering"
)

// Show the actual denominators behind the verdict, including the groups
// that changed in relative size. Never share the entry configuration.
func (b *Builder) Comparison(r metering.QualityReview) {
	if r.Common > 0 && !r.Overflow && r.Verdict != "insufficient" {
		b.add(fmt.Sprintf("仅共有组，按两期组占比的均值加权。构成变化 %+.2f 个百分点，同组变化 %+.2f 个百分点", r.MixChange*100, r.RateChange*100), "")
	}
	b.Omit(max(0, r.Total-3))
	for i, g := range r.Groups[:min(3, len(r.Groups))] {
		x, y := g.Previous, g.Current
		s := fmt.Sprintf("入口组 %d · 用途 %s，完成 上期 %d/%d → 本期 %d/%d", i+1, purpose(g.Purpose), x.Success, x.Requests, y.Success, y.Requests)
		if x.Signals.FallbackSamples > 0 && y.Signals.FallbackSamples > 0 {
			s += fmt.Sprintf("，回退 %d/%d → %d/%d", x.Signals.Fallbacks, x.Signals.FallbackSamples, y.Signals.Fallbacks, y.Signals.FallbackSamples)
		}
		b.add(s, "")
	}
}
