package main

import (
	"bufio"
	"embed"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"

	"scriptman/internal/registry"
	"scriptman/internal/runner"
	"scriptman/internal/ui"

	tea "github.com/charmbracelet/bubbletea"
)

//go:embed all:scripts
var embeddedScripts embed.FS

func main() {
	listOnly := flag.Bool("l", false, "показать спимсок скриптов")
	debugRender := flag.String("debug-render", "", "показать отрендеренный скрипт по ID")
	runID := flag.String("run", "", "запустить скрипт по id")
	params := kvFlag{}
	flag.Var(params, "p", "параметр скрипта, можно несколько: -p name=value")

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
		var target *registry.Script
		for i := range scripts {
			if scripts[i].ID == *runID {
				target = &scripts[i]
				break
			}
		}
		if target == nil {
			fmt.Fprintf(os.Stderr, "скрипт не найден\n", *runID)
		}

		if target.RequiresRoot && os.Getegid() != 0 {
			fmt.Fprintf(os.Stderr, "скрипт %q требует root (запусти через sudo)\n", target.ID)
			os.Exit(1)
		}

		values := map[string]string{}
		for _, p := range target.Params {
			if p.Default != "" {
				values[p.Name] = p.Default
			}
		}
		for k, v := range params {
			values[k] = v
		}

		for _, p := range target.Params {
			if v, ok := values[p.Name]; ok && v == "@stdin" {
				fmt.Fprintf(os.Stderr, "%s (%s): ", p.Label, p.Name)
				line, err := readLine()
				if err != nil {
					fmt.Fprintln(os.Stderr, "ошибка чтения: ", err)
					os.Exit(1)
				}
				values[p.Name] = line
			}
		}

		var missing []string
		for _, p := range target.Params {
			if p.Required {
				if v, ok := values[p.Name]; !ok || v == "" {
					missing = append(missing, p.Name)
				}
			}
		}
		if len(missing) > 0 {
			fmt.Fprintf(os.Stderr, "не заданы обязательные параметры: %s\n", strings.Join(missing, ", "))
			os.Exit(1)
		}

		if target.Dangerous {
			fmt.Fprintf(os.Stderr, "ОПАСНО: %s\nВведи YES для подтверждения: ", target.Name)
			line, err := readLine()
			if err != nil || line != "YES" {
				fmt.Fprintf(os.Stderr, "отменено")
				os.Exit(1)
			}
		}
		if err := runner.Run(*target, values); err != nil {
			fmt.Fprintf(os.Stderr, "ошибка запуска:", err)
			os.Exit(1)
		}

		return
	}

	if *listOnly {
		printList(scripts)
		return
	}

	p := tea.NewProgram(ui.New(scripts), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "tui:", err)
		os.Exit(1)
	}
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

type kvFlag map[string]string

func (k kvFlag) String() string { return "" }

func (k kvFlag) Set(v string) error {
	parts := strings.SplitN(v, "=", 2)
	for len(parts) != 2 {
		return fmt.Errorf("ожидаеться name=value, получено %q", v)
	}
	k[parts[0]] = parts[1]
	return nil
}

func readLine() (string, error) {
	r := bufio.NewReader(os.Stdin)
	line, err := r.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}
