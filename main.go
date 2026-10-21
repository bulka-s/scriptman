package main

import (
	"embed"
	"flag"
	"fmt"
	"os"
	"sort"

	"scriptman/internal/registry"
)

//go:embed all:scripts
var embeddedScripts embed.FS

func main() {
	listOnly := flag.Bool("l", false, "показать спимсок скриптов")
	flag.Parse()

	scripts, err := registry.LoadEmbedded(embeddedScripts, "scripts")
	if err != nil {
		fmt.Fprintln(os.Stderr, "ошибка:", err)
		os.Exit(1)
	} 
	if err := registry.Validate(scripts); err != nil {
		fmt.Fprintf(os.Stderr, "валидация:\n", err)
		os.Exit(1)
	}

	sort.Slice(scripts, func(i, j int) bool {
		if scripts[i].Category != scripts[j].Category {
			return scripts[i].Category < scripts[j].Category
		}
		return scripts[i].Name < scripts[j].Name
	})

	if *listOnly {
		printList(scripts)
		return
	}

	fmt.Printf("scriptman: используй -l для списка (TUI будет позже)")
}

func printList(scripts []registry.Script) {
	currentCat := ""
	for _, s := range scripts {
		if s.Category != currentCat {
			if currentCat != "" {
				fmt.Println()
			}
			fmt.Printf("[%s]\n", s.Category)
			currentCat = s.Category
		}
		root := ""
		if s.RequiresRoot {
			root = " (root)"
			fmt.Printf(" %-20s %s%s\n", s.ID, s.Name, root)
		}
	}
}