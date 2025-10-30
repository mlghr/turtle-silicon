package main

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"turtlesilicon/pkg/patching"
	"turtlesilicon/pkg/paths"
	"turtlesilicon/pkg/ui"
)

const appVersion = "1.0.5"

func main() {
	myApp := app.NewWithID("com.tairasu.turtlesilicon")
	myWindow := myApp.NewWindow("TurtleSilicon v" + appVersion)
	myWindow.Resize(fyne.NewSize(650, 450))
	myWindow.SetFixedSize(true)

	content := ui.CreateUI(myWindow)
	myWindow.SetContent(content)

	// Show the window
	myWindow.Show()

	// Run patches on startup in a goroutine to avoid blocking the UI
	go func() {
		if paths.CrossoverPath != "" {
			if err := patching.PatchCrossOverFiles(paths.CrossoverPath); err != nil {
				log.Println("Startup CrossOver patch failed:", err)
			} else {
				log.Println("CrossOver patched successfully on startup")
			}
		}

		if paths.TurtlewowPath != "" {
			if err := patching.PatchTurtleWoWFiles(paths.TurtlewowPath); err != nil {
				log.Println("Startup TurtleWoW patch failed:", err)
			} else {
				log.Println("TurtleWoW patched successfully on startup")
			}
		}
	}()

	myApp.Run()
}
