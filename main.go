package main

import (
	"embed"
	"flag"
	"fmt"
	"os"
	"sort"

	"scriptman/internal/registry"
	"scriptman/internal/runner"
)

//go:embed all:scripts
var embeddedScripts embed.FS

func main() {
	listOnly := flag.Bool("l", false, "показать спимсок скриптов")
	debugRender := flag.String("debug-render", "", "показать отрендеренный скрипт по ID")
	runID := flag.String("run", "", "запустить скрипт по id")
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

	if *debugRender != "" {
		for _, s := range scripts {
			if s.ID == *debugRender {
				values := map[string]string{}
				for _, p := range s.Params {
					if p.Default != "" {
						values[p.Name] = p.Default
					} else {
						values[p.Name] = "ЗАГЛУШКА"
					}
				}
				out, err := runner.Render(s, values)
				if err != nil {
					fmt.Fprintln(os.Stderr, err)
					os.Exit(1)
				}
				fmt.Println(out)
				return
			}
		}
		fmt.Fprintf(os.Stderr, "скрипт %q не найден\n", *debugRender)
		os.Exit(1)
	}

	if *runID != "" {
		for _, s := range scripts {
			if s.ID == *runID {
				values := map[string]string{}
				for _, p := range s.Params {
					if p.Default != "" {
						values[p.Name] = p.Default
					}
				}
				if err := runner.Run(s, values); err != nil {
					fmt.Fprintln(os.Stderr, "ошибка запуска: ", err)
					os.Exit(1)
				}
				return
			}
		}
		fmt.Fprintf(os.Stderr, "скрипт %q не найден\n", *runID)
		os.Exit(1)
	}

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
		}
		fmt.Printf(" %-20s %s%s\n", s.ID, s.Name, root)
	}
}
