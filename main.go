package main

import (
	"gerbil/ui"
	"log"
	"github.com/gdamore/tcell/v2"
)

const LONG_EXAMPLE_TEXT = `Person A: Hey, did you finish the homework yet?

Person B: Not yet, I’m still stuck on question three.

Person A: Which part is confusing you?

Person B: The subnetting section. It never clicks for me.

Person A: Want me to walk you through it?

Person B: Yes please, that would help a lot.

Person A: Okay, what IP range did they give you?

Person B: It starts with 192.168.20.0/26.

Person A: Alright, so first calculate how many hosts each subnet supports…

Person B: Ohhh, got it now—thanks!`

func main() {
	app_screen, err := tcell.NewScreen()
	if err != nil {
		log.Fatal(err)
	}
	defer app_screen.Fini()
	err = app_screen.Init()
	if err != nil {
		log.Fatal(err)
	}
	app_screen.SetStyle(tcell.StyleDefault)
	app_screen.Clear()
	ui.RenderNewLines = true
	c_box := ui.New_Contact_Box(0,0,35,35,tcell.ColorDeepPink,tcell.ColorDarkRed)
	c_box.Contacts = append(c_box.Contacts,"Gooner","John Pork","FReak Bokbb", "Server")
	c_box.HighLighted_Contact = 1
	c_box.Render(app_screen)
	app_screen.Show()
	for {
		event := app_screen.PollEvent()
		switch a := event.(type) {
		case *tcell.EventKey:
			_ = a.Key()
			return
		}
	}
}
