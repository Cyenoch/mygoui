package headlessexamples

import (
	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygostack/selection"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Accordion() {
	topics := []string{"Shipping", "Returns", "Refunds"}
	details := map[string]string{
		"Shipping": "Orders ship within 2 business days.",
		"Returns":  "Return unused items within 30 days.",
		"Refunds":  "Refunds go to your original payment method.",
	}
	open := selection.New[string](selection.Options{Mode: selection.Single})
	// Sync writes selection signals, so initialize them in the first UI event.
	ui.OnCleanup(ui.Current().After(0, func() {
		open.Sync(topics)
		open.Select("Shipping")
	}))
	faq := headless.Accordion(open, "Order help")
	faq.Root.Style(s.Width(s.Fill), s.MaxWidth(320), s.Gap(4)).Children(func() {
		for _, topic := range topics {
			part := faq.Item(topic, topic)
			part.Trigger.Style(s.Align(s.Center), s.Gap(9), s.Padding(7, 9),
				s.Radius(8), s.Background(s.Palette.Surface),
				s.Hover(s.Background(s.Palette.SurfaceHover))).Children(func() {
				ui.Text(topic).Style(s.Grow(1), s.FontWeight(s.Semibold))
				ui.Icon(lucide.ChevronRight()).AccessHidden(true).Style(s.Size(15),
					headless.ControlMotion().Attr(), s.When(func() bool { return open.IsSelected(topic) }, s.Rotate(90)))
			})
			part.Panel(func(panel ui.Element) {
				panel.Style(s.Padding(4, 9, 10))
				ui.Text(details[topic]).Style(s.NoWrap(false), s.TextColor(s.Palette.TextMuted))
			})
		}
	})
}
