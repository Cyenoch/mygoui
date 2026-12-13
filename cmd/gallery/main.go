package main

import (
	"log"

	"github.com/Cyenoch/mygoui/internal/gallery"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title: "mygoui · Gallery", Width: 1220, Height: 840,
			MinWidth: 820, MinHeight: 560, Content: ui.View(gallery.View),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
