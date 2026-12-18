package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const version = "1.0.0"
const usage = "usage: ara2024 [demo|scan <file.json>|grafico [path]|serve|--version] [--lang en|pt|es]"

func main() {
	args := os.Args[1:]
	for i, arg := range args {
		if arg == "--lang" {
			if i+1 >= len(args) || (args[i+1] != "en" && args[i+1] != "pt" && args[i+1] != "es") {
				fmt.Fprintln(os.Stderr, usage)
				os.Exit(2)
			}
			args = append(args[:i], args[i+2:]...)
			break
		}
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "demo":
		fmt.Println(DemoText())
	case "--version":
		fmt.Println("ara2024", version)
	case "scan":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, usage)
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var body struct {
			Items []Item `json:"items"`
		}
		if err := json.Unmarshal(data, &body); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		out, _ := json.MarshalIndent(MakePayload(body.Items), "", "  ")
		fmt.Println(string(out))
	case "grafico":
		svg := GraficoSVG(nil)
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(svg)
		}
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
}
