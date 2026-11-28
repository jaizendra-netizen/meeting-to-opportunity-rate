package main

import (
	"fmt"
	"os"

	mtor "github.com/jaizendra-netizen/meeting-to-opportunity-rate"
)

func main() {
	if len(os.Args) < 2 || os.Args[1] == "-h" || os.Args[1] == "--help" {
		fmt.Fprintln(os.Stderr, "usage: meeting-to-opportunity-rate sources.csv\nCSV columns: source, meetings_held, opportunities. More: https://www.onegtmlab.dev/glossary/sales-qualified-lead")
		os.Exit(2)
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	defer f.Close()
	src, err := mtor.FromCSV(f)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Print(mtor.Render(src))
}
