package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const version = "1.0.0"

func main() {
	args := os.Args[1:]
	// accept --lang en|pt|es anywhere (CLI text stays English, the main language)
	filtered := args[:0]
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" && i+1 < len(args) {
			i++
			continue
		}
		filtered = append(filtered, args[i])
	}
	args = filtered
	if len(args) == 0 {
		usage()
		os.Exit(2)
	}
	switch args[0] {
	case "--version", "version":
		fmt.Printf("ara1880 %s\n", version)
	case "demo":
		fmt.Print(DemoText())
	case "audit":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1880 audit <file.json>")
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fatal(err)
		}
		res, err := Analyze(data)
		if err != nil {
			fatal(err)
		}
		out, _ := json.MarshalIndent(res, "", "  ")
		fmt.Println(string(out))
	case "grafico":
		svg := GraficoSVG()
		if len(args) >= 2 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fatal(err)
			}
		} else {
			fmt.Print(svg)
		}
	case "serve":
		if err := Serve(); err != nil {
			fatal(err)
		}
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Println("usage: ara1880 demo | audit <file.json> | grafico [path] | serve | --version [--lang en|pt|es]")
}
func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
