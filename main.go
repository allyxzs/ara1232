package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	raw := os.Args[1:]
	var args []string
	for i := 0; i < len(raw); i++ {
		if raw[i] == "--lang" {
			if i+1 >= len(raw) || (raw[i+1] != "en" && raw[i+1] != "pt" && raw[i+1] != "es") {
				fmt.Fprintln(os.Stderr, "--lang must be en|pt|es")
				os.Exit(2)
			}
			i++
			continue
		}
		args = append(args, raw[i])
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	var err error
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1232 1.0.0")
	case "demo":
		printJSON(demoSPC())
	case "spc":
		if len(args) < 2 {
			err = fmt.Errorf("usage: spc <file.json>")
			break
		}
		var data []byte
		data, err = os.ReadFile(args[1])
		if err == nil {
			var in SPCInput
			if err = json.Unmarshal(data, &in); err == nil {
				var res SPCResult
				if res, err = computeSPC(in); err == nil {
					printJSON(res)
				}
			}
		}
	case "grafico":
		if len(args) > 1 {
			err = os.WriteFile(args[1], []byte(graficoSVG()), 0o644)
		} else {
			fmt.Print(graficoSVG())
		}
	case "serve":
		err = serve()
	default:
		fmt.Fprintln(os.Stderr, "usage: demo | spc <file.json> | grafico [path] | serve | --version [--lang en|pt|es]")
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func printJSON(v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(string(b))
}
