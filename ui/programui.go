package ui

import "github.com/gdamore/tcell/v2"

const(
	DEFAULT_WIDTH = 125
	DEFAULT_HEIGHT = 50
	DEFAULT_CENTER_X = 125 / 2
	DEFAULT_CENTER_Y = 50 / 2
	MSG_DSPLAY_WIDTH = 30
	MSG_DSPLAY_HEIGHT = 30
)

type Program_ui struct{
	Msgs Message_Display_Box
	Contacts Contacts_Bar
	Input Input_Box
	ScaleX,ScaleY float32
}
func (UI Program_ui)Render(scrn tcell.Screen){
	
}
func Init_Ui(scrn tcell.Screen)(ret Program_ui){
	w,h := scrn.Size()
	ret.ScaleX = float32(w)/ float32(DEFAULT_WIDTH)
	ret.ScaleY = float32(h) / float32(DEFAULT_HEIGHT)
	box_X := (DEFAULT_CENTER_X - MSG_DSPLAY_WIDTH) * ret.ScaleX
	box_Y := (DEFAULT_CENTER_Y - MSG_DSPLAY_HEIGHT) * ret.ScaleY
	ret.Msgs = New_Message_Display_Box(int(box_X),int(box_Y),(MSG_DSPLAY_WIDTH),(MSG_DSPLAY_HEIGHT),tcell.ColorDarkCyan,tcell.ColorLightGray)
	return
}
