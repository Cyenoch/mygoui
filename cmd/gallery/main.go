package main

import (
	"log"
	"runtime"

	kit "github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/gallery"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	mygo.App.WhenReady(func() {
		chrome := kit.WindowChrome{
			Title:          "MyGo UI · Gallery",
			Width:          1440,
			Height:         900,
			MinWidth:       720,
			MinHeight:      560,
			TitleBarHeight: 52,
			StateKey:       "mygoui-gallery",
			Content:        ui.View(gallery.View),
		}
		if runtime.GOOS == "darwin" {
			chrome.TrafficLightPosition = &mygo.Point{X: 16, Y: 19}
		}
		mygo.NewWindow(kit.WindowOptions(chrome))
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
