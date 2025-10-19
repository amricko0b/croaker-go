package tui

import (
	"os"
	"os/exec"
	"runtime"
)

func ClearScreen() error {
	switch runtime.GOOS {
	case "linux", "darwin":
		cmd := exec.Command("clear")
		cmd.Stdout = os.Stdout
		return cmd.Run()
	case "windows":
		cmd := exec.Command("cmd", "/c", "cls")
		cmd.Stdout = os.Stdout
		return cmd.Run()
	default:
		panic("Unsupported operating system for screen clearing")
	}
}

func PanicIf(err error) {
	if err != nil {
		panic(err)
	}
}
