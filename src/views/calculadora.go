package views

import (
	"calculadora/src/core"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func MostrarCalculadora(w fyne.Window) {
	w.SetTitle("Calculadora")
	contaEntry := widget.NewEntry()
	contaEntry.PlaceHolder = "Digite sua conta aqui"
	resultadoEntry := widget.NewLabel("Resultado")
	var rows []fyne.CanvasObject
	rows = append(rows, contaEntry)
	rows = append(rows, resultadoEntry)

	editarConta := func(token rune) {
		contaEntry.TypedRune(token)
	}

	elevar := func() {
		editarConta(rune('^'))
	}

	calcularResto := func() {
		editarConta(rune('%'))
	}

	dividir := func() {
		editarConta(rune('/'))
	}

	multiplicar := func() {
		editarConta(rune('*'))
	}

	limpar := func() {
		contaEntry.SetText("")
		contaEntry.Refresh()
		resultadoEntry.SetText("Resultado")
		resultadoEntry.Refresh()
	}

	digitarSete := func() {
		editarConta(rune('7'))
	}

	digitarOito := func() {
		editarConta(rune('8'))
	}

	digitarNove := func() {
		editarConta(rune('9'))
	}

	subtrair := func() {
		editarConta(rune('-'))
	}

	voltar := func() {
		contaEntry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	}

	digitarQuatro := func() {
		editarConta(rune('4'))
	}

	digitarCinco := func() {
		editarConta(rune('5'))
	}

	digitarSeis := func() {
		editarConta(rune('6'))
	}

	somar := func() {
		editarConta(rune('+'))
	}

	adiantar := func() {
		contaEntry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	}

	digitarUm := func() {
		editarConta(rune('1'))
	}

	digitarDois := func() {
		editarConta(rune('2'))
	}

	digitarTres := func() {
		editarConta(rune('3'))
	}

	abrirParenteses := func() {
		editarConta(rune('('))
	}

	fecharParenteses := func() {
		editarConta(rune(')'))
	}

	digitarZero := func() {
		editarConta(rune('0'))
	}

	digitarVirgula := func() {
		editarConta(rune(','))
	}

	apagar := func() {
		contaEntry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyBackspace})
	}

	calcular := func() {
		resultado, err := core.Calcular(strings.ReplaceAll(contaEntry.Text, ",", "."))
		if err != nil {
			dialog.ShowError(err, w)
			return
		}
		resultadoMostrado := strconv.FormatFloat(resultado, 'g', -1, 64)
		resultadoEntry.SetText(strings.Replace(resultadoMostrado, ".", ",", 1))
		w.Canvas().Focus(contaEntry)
	}

	contaEntry.OnSubmitted = func(string) {
		calcular()
	}

	rows = append(rows, container.NewGridWithColumns(
		5,
		widget.NewButton(" ^ ", elevar),
		widget.NewButton(" % ", calcularResto),
		widget.NewButton(" / ", dividir),
		widget.NewButton(" * ", multiplicar),
		widget.NewButton(" C ", limpar),
	))
	rows = append(rows, container.NewGridWithColumns(
		5,
		widget.NewButton(" 7 ", digitarSete),
		widget.NewButton(" 8 ", digitarOito),
		widget.NewButton(" 9 ", digitarNove),
		widget.NewButton(" - ", subtrair),
		widget.NewButton(" ← ", voltar),
	))
	rows = append(rows, container.NewGridWithColumns(
		5,
		widget.NewButton(" 4 ", digitarQuatro),
		widget.NewButton(" 5 ", digitarCinco),
		widget.NewButton(" 6 ", digitarSeis),
		widget.NewButton(" + ", somar),
		widget.NewButton(" → ", adiantar),
	))
	rows = append(rows, container.NewGridWithColumns(
		5,
		widget.NewButton(" 1 ", digitarUm),
		widget.NewButton(" 2 ", digitarDois),
		widget.NewButton(" 3 ", digitarTres),
		widget.NewButton(" ( ", abrirParenteses),
		widget.NewButton(" ) ", fecharParenteses),
	))
	rows = append(rows, container.NewGridWithColumns(
		5,
		widget.NewButton(" 0 ", digitarZero),
		widget.NewButton(" , ", digitarVirgula),
		widget.NewButton(" x ", apagar),
		widget.NewButton(" = ", calcular),
	))
	w.SetContent(container.NewCenter(container.NewVBox(rows...)))
}
