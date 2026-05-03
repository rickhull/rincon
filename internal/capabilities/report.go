package capabilities

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

// PrintReport writes a human-readable capabilities report to w. Format
// mirrors diagnostics.PrintDiagnostics: bracketed sections, plain text,
// no JSON.
func PrintReport(w io.Writer, status map[string]HarnessStatus) {
	fmt.Fprintln(w, "Rincon Capabilities")
	fmt.Fprintln(w)

	fmt.Fprintln(w, "[harnesses]")
	htw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, name := range SortedHarnessNames() {
		s := status[name]
		if s.Available {
			fmt.Fprintf(htw, "%s:\t%s\n", name, s.Path)
		} else {
			fmt.Fprintf(htw, "%s:\tmissing\n", name)
		}
	}
	htw.Flush()
	fmt.Fprintln(w)

	fmt.Fprintln(w, "[capabilities]")
	ctw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(ctw, "CAPABILITY\tTIER\tAVAIL\tPREFERRED\tHARNESSES")
	for _, e := range Catalog {
		avail, _, preferred := ResolveEntry(e, status)
		if preferred == "" {
			preferred = "-"
		}
		harnesses := "-"
		if len(avail) > 0 {
			harnesses = strings.Join(avail, ", ")
		}
		fmt.Fprintf(ctw, "%s\t%s\t%d/%d\t%s\t%s\n",
			e.Name, e.Tier, len(avail), len(e.Priority), preferred, harnesses)
	}
	ctw.Flush()
}
