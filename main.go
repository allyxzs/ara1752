package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: ara1752 <demo|plan <file.json>|grafico [out.svg]|serve|--version>")
		os.Exit(1)
	}
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara1752 1.0.0")
	case "demo":
		printReport(build(demoInput()))
	case "plan":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1752 plan <file.json>")
			os.Exit(1)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "cannot read", args[1], err)
			os.Exit(1)
		}
		printReport(build(parseInput(data)))
	case "grafico":
		if len(args) >= 2 {
			if err := os.WriteFile(args[1], []byte(graficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Println("wrote", args[1])
		} else {
			fmt.Print(graficoSVG())
		}
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1752 <demo|plan <file.json>|grafico [out.svg]|serve|--version>")
		os.Exit(1)
	}
}
