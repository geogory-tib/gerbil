package ui

import "github.com/gdamore/tcell/v2"

const(
	DEFAULT_WIDTH = 400
	DEFAULT_HEIGHT = 400
	DEFAULT_CENTER_X = 400 / 2
	DEFAULT_CENTER_Y = 400/ 2
	MSG_DSPLAY_WIDTH = 400
	MSG_DSPLAY_HEIGHT = 250
	CONTACTS_WIDTH = 100
	CONTACTS_HEIGHT = 400
	INPUT_HEIGHT = DEFAULT_HEIGHT - MSG_DSPLAY_HEIGHT
	INPUT_WIDTH  = 300 
)
type Color_Scheme struct{
	Inside_Color 	tcell.Color
	Outside_Color 	tcell.Color
}

type Program_Ui struct{
	Msgs Message_Display_Box
	Contacts Contacts_Bar
	Input Input_Box
	ScaleX,ScaleY float32
	Colors Color_Scheme
}
func (UI *Program_Ui)Render(scrn tcell.Screen){
	UI.Msgs.Render(scrn)
	UI.Contacts.Render(scrn)
	UI.Input.Render(scrn)
}
func Init_Ui(scrn tcell.Screen)(ret Program_Ui){
	ret.Colors.Inside_Color = tcell.ColorDarkGray
	ret.Colors.Outside_Color = tcell.ColorDarkCyan
	w,h := scrn.Size()
	ret.ScaleX = float32(w) / float32(DEFAULT_WIDTH)
	ret.ScaleY = float32(h) / float32(DEFAULT_HEIGHT)
	box_scaled_l := int(MSG_DSPLAY_HEIGHT * ret.ScaleY)
	box_scaled_w := int(MSG_DSPLAY_WIDTH * ret.ScaleX)
	box_X := int((DEFAULT_CENTER_X) * ret.ScaleX) - box_scaled_w / 2
	ret.Msgs = New_Message_Display_Box(box_X,0,box_scaled_l,box_scaled_w,ret.Colors.Outside_Color,ret.Colors.Inside_Color)
	input_scaled_x := int((0 + CONTACTS_WIDTH) * ret.ScaleX)
	input_scaled_y := int((0 + MSG_DSPLAY_HEIGHT) * ret.ScaleY)
	input_scaled_l := int(INPUT_HEIGHT * ret.ScaleY)
	input_scale_w := int((INPUT_WIDTH) * ret.ScaleX)
	ret.Input = New_Input_Box(input_scaled_x,input_scaled_y,input_scaled_l,input_scale_w,ret.Colors.Outside_Color,ret.Colors.Inside_Color)
	contacts_scaled_l := int(CONTACTS_HEIGHT * ret.ScaleY)
	contacts_scaled_w := int(CONTACTS_WIDTH * ret.ScaleX)
	ret.Contacts = New_Contact_Box(0,0,contacts_scaled_l,contacts_scaled_w,ret.Colors.Outside_Color,ret.Colors.Inside_Color)
	return
}
