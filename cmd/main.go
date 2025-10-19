package main

import (
	"os"

	"github.com/amricko0b/croaker-go/cmd/valpar"
	"github.com/amricko0b/croaker-go/tui"

	"github.com/charmbracelet/huh"
)

type userSelection int

const (
	valPar userSelection = iota
	exit
)

func main() {

	var selection userSelection
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[userSelection]().
				Title("Select problem").
				Options(
					huh.NewOption("Valid parentheses expression", valPar),
					huh.NewOption("Exit", exit),
				).
				Value(&selection),
		),
	)

	tui.PanicIf(tui.ClearScreen())
	if err := form.Run(); err != nil {
		tui.PanicIf(err)
	}

	switch selection {
	case valPar:
		valpar.NewApp().Run()
	case exit:
		os.Exit(0)
	}
}
