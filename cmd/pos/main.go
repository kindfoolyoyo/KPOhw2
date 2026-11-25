package main

import (
	"flag"
	"fmt"
	"os"

	"kpohw2/internal/bootstrap"
)

func main() {
	path := flag.String("data", "data/gradebook.json", "путь к JSON-ведомости")
	flag.Parse()
	app, err := bootstrap.Build(*path, os.Stdin, os.Stdout)
	if err == nil {
		err = app.Run()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка:", err)
		os.Exit(1)
	}
}
