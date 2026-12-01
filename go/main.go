package main

import (
	"fmt"
	"os"
)

func run() error {
	if len(os.Args) == 2 && os.Args[1] == "--help" {
		fmt.Println("Usage: labstruct-go --file PATH --query 'COMMAND name [arguments]'\nTypes: M F L S Q. AVL value search (TFIND) is supported; other AVL operations use the C++ executable. See README.md.")
		return nil
	}
	file, query := "", ""
	for i := 1; i < len(os.Args); i += 2 {
		if i+1 >= len(os.Args) {
			return fmt.Errorf("missing option value")
		}
		if os.Args[i] == "--file" && file == "" {
			file = os.Args[i+1]
		} else if os.Args[i] == "--query" && query == "" {
			query = os.Args[i+1]
		} else {
			return fmt.Errorf("unknown or duplicate option")
		}
	}
	if file == "" || query == "" {
		return fmt.Errorf("required: --file PATH --query 'COMMAND name [arguments]'")
	}
	db, e := load(file)
	if e != nil {
		return e
	}
	out, changed, e := db.Execute(query)
	if e != nil {
		return e
	}
	if changed {
		if e = db.Save(file); e != nil {
			return e
		}
	}
	fmt.Println(out)
	return nil
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, "Error:", e)
		os.Exit(1)
	}
}
