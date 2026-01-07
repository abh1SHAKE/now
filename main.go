package main

import "os"
import "fmt"

import "github.com/nsf/termbox-go"
import "github.com/mattn/go-runewidth"

func printMessage(col, row int, fg, bg termbox.Attribute, message string) {
	for _, ch := range message {
		termbox.SetCell(col, row, ch, fg, bg)
		col += runewidth.RuneWidth(ch)
	}
}

func runEditor() {
	err := termbox.Init()
	
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	defer termbox.Close()

	termbox.Clear(termbox.ColorDefault, termbox.ColorDefault)
	printMessage(0, 0, termbox.ColorDefault, termbox.ColorDefault, "now (abhi)")
	termbox.Flush()
	termbox.PollEvent()
}

func main() {
	runEditor()
}