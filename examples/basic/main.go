// Command basic demonstrates a small native application using mygoui.
package main

import (
	"fmt"
	"log"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/fonts"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func main() {
	if err := fonts.Register(); err != nil {
		log.Fatal(err)
	}
	theme.Configure(theme.Preferences{FontFamily: fonts.Family, HeadingFontFamily: fonts.Family})
	mygo.App.SetName("MyGo UI")
	mygo.App.OnWindowAllClosed(func() { mygo.App.Quit() })
	mygo.App.WhenReady(func() {
		count := ui.NewSignal(0)
		mygo.NewWindow(mygo.WindowOptions{
			Title: "MyGo UI", Width: 520, Height: 380,
			Content: ui.View(func() {
				c := ui.Current()
				theme.Apply()
				ui.Column().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Padding(theme.Space24),
					s.Gap(theme.Space16),
					s.Background(func() s.Color { return theme.ColorsFor(c).Background }),
					s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }),
				).Children(func() {
					mygoui.Card(mygoui.CardOptions{}, func() {
						mygoui.CardHeader(func() {
							mygoui.CardTitle("MyGo UI components")
							mygoui.CardDescription("Caller-owned state. Native controls.")
						})
						mygoui.CardContent(func() {
							ui.Dynamic(func() {
								mygoui.Paragraph(fmt.Sprintf("Count: %d", count.Get()), false)
							})
							mygoui.Chip(mygoui.ChipOptions{
								Label: "Live", Color: mygoui.ColorSuccess, Variant: mygoui.ChipSoft,
							})
						})
						mygoui.CardFooter(func() {
							mygoui.Button(mygoui.ButtonOptions{
								Label: "Increment", OnClick: func() { count.Update(func(n int) int { return n + 1 }) },
							})
							mygoui.Button(mygoui.ButtonOptions{
								Label: "Reset", Variant: mygoui.ButtonSecondary,
								OnClick: func() { count.Set(0) },
							})
						})
					})
				})
			}),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
