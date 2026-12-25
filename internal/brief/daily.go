package brief

import (
	"fmt"

	"github.com/yyy144250/seikogw/internal/metering"
)

// Daily receives no display names. Never reuse a local session key as the
// shareable label, even if the user chose to include samples or prices.
func (b *Builder) Daily(total, unassigned metering.Totals, categories, sessions, purposes []metering.Spend) {
	b.local.Summary = "今日出口 · " + b.usage(total)
	b.add(b.usage(total), "")
	if unassigned.Requests > 0 {
		b.add("未归属会话 · "+b.usage(unassigned), "")
	}
	for _, g := range categories {
		switch g.Kind {
		case "failure":
			b.add("失败或受限 · "+b.usage(g.Totals), "")
		case "canceled":
			b.add("取消 · "+b.usage(g.Totals), "")
		case "auxiliary":
			b.add("排除失败或受限和取消后的辅助调用 · "+b.usage(g.Totals), "")
		}
	}
	for i, s := range sessions[:min(3, len(sessions))] {
		b.add(fmt.Sprintf("按已上报用量排序的会话 %d · %s", i+1, b.usage(s.Totals)), "")
	}
	for _, g := range purposes[:min(3, len(purposes))] {
		b.Group(false, g.Kind, false, g.Totals)
	}
}
