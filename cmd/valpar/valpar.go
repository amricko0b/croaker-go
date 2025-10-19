package valpar

import (
	"errors"

	"github.com/amricko0b/croaker-go/problem/valpar"
	"github.com/amricko0b/croaker-go/tui"

	"github.com/charmbracelet/huh"
)

type App struct {
	form *huh.Form
	expr string
}

func (app *App) Run() {
	tui.PanicIf(tui.ClearScreen())

	if err := app.form.Run(); err != nil {
		tui.PanicIf(err)
	}

	if valid, err := valpar.IsValidExpression(app.expr); err != nil {
		tui.PrintError(err.Error())
	} else if valid {
		tui.PrintSuccess("Your expression is valid!")
	} else {
		tui.PrintError("Your expression is invalid!")
	}
}

func NewApp() *App {
	app := new(App)
	app.form = huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Title("Enter your expression: ").
				Value(&app.expr).
				Validate(func(s string) error {
					if len(s) == 0 {
						return errors.New("expression is empty")
					}
					return nil
				}),
		),
	)

	return app
}
