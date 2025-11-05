package views

import (
	"fyne.io/fyne/v2/app"
)

func MostrarTela() {
	a := app.New()
	w := a.NewWindow("Calculadora")
	MostrarCalculadora(w)
	w.CenterOnScreen()
	w.ShowAndRun()
}
