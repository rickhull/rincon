package forge

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stderr)
		return 1
	}

	switch args[0] {
	case "list":
		if len(args) != 1 {
			usage(stderr)
			return 1
		}
		items, err := All()
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		for _, item := range items {
			cli := item.CLI
			if cli == "" {
				cli = "-"
			}
			fmt.Fprintf(stdout, "%s: %s (%s)\n", item.Key, item.Hostname, cli)
		}
		return 0

	case "table":
		if len(args) != 1 {
			usage(stderr)
			return 1
		}
		items, err := All()
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprintf(stdout, "%-14s  %-24s  %-8s  %s\n", "key", "hostname", "cli", "name")
		fmt.Fprintf(stdout, "%-14s  %-24s  %-8s  %s\n", "---", "--------", "---", "----")
		for _, item := range items {
			fmt.Fprintf(stdout, "%-14s  %-24s  %-8s  %s\n", item.Key, dash(item.Hostname), dash(item.CLI), dash(item.Name))
		}
		return 0

	case "json":
		if len(args) != 1 {
			usage(stderr)
			return 1
		}
		items, err := All()
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if err := json.NewEncoder(stdout).Encode(items); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0

	case "enabled":
		if len(args) != 1 {
			usage(stderr)
			return 1
		}
		items, err := Enabled()
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprintln(stdout, strings.Join(items, " "))
		return 0

	case "allowed":
		if len(args) != 2 {
			usage(stderr)
			return 1
		}
		ok, err := Allowed(args[1])
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if ok {
			return 0
		}
		return 1

	case "enable":
		if len(args) != 2 {
			usage(stderr)
			return 1
		}
		if err := Enable(args[1]); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0

	case "disable":
		if len(args) != 2 {
			usage(stderr)
			return 1
		}
		if err := Disable(args[1]); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	}

	if strings.HasPrefix(args[0], "keys.") {
		if len(args) != 1 {
			usage(stderr)
			return 1
		}
		filter := strings.TrimPrefix(args[0], "keys.")
		field, value, ok := strings.Cut(filter, "=")
		if !ok || field == "" || value == "" {
			usage(stderr)
			return 1
		}
		keys, err := KeysByField(field, value)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		for _, key := range keys {
			fmt.Fprintln(stdout, key)
		}
		return 0
	}

	if len(args) == 2 {
		item, ok, err := Lookup(args[0])
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if !ok {
			if hostItem, hostOK, err := LookupHostname(args[0]); err != nil {
				fmt.Fprintln(stderr, err)
			} else if hostOK {
				fmt.Fprintf(stderr, "rincon forge: lookup requires a key, not a hostname: %s (try: rincon forge %s %s)\n", args[0], hostItem.Key, args[1])
			} else {
				fmt.Fprintf(stderr, "rincon forge: unknown key: %s\n", args[0])
			}
			return 1
		}
		value, ok := Field(item, args[1])
		if !ok {
			fmt.Fprintf(stderr, "rincon forge: no field %s for key: %s\n", args[1], args[0])
			return 1
		}
		fmt.Fprintln(stdout, value)
		return 0
	}

	if len(args) == 1 {
		arg := args[0]
		if strings.Contains(arg, ".") {
			key, field, _ := strings.Cut(arg, ".")
			item, ok, err := Lookup(key)
			if err != nil {
				fmt.Fprintln(stderr, err)
				return 1
			}
			if !ok {
				fmt.Fprintf(stderr, "rincon forge: unknown forge: %s\n", arg)
				return 1
			}
			value, ok := Field(item, field)
			if !ok {
				fmt.Fprintf(stderr, "rincon forge: no field %s for key: %s\n", field, key)
				return 1
			}
			fmt.Fprintln(stdout, value)
			return 0
		}

		item, ok, err := ResolveKey(arg)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if !ok {
			fmt.Fprintf(stderr, "rincon forge: unknown forge: %s\n", arg)
			return 1
		}
		printFields(stdout, item)
		return 0
	}

	usage(stderr)
	return 1
}

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func printFields(w io.Writer, item Metadata) {
	if item.Hostname != "" {
		fmt.Fprintf(w, "%s.hostname=%s\n", item.Key, item.Hostname)
	}
	if item.Name != "" {
		fmt.Fprintf(w, "%s.name=%s\n", item.Key, item.Name)
	}
	if item.CLI != "" {
		fmt.Fprintf(w, "%s.cli=%s\n", item.Key, item.CLI)
	}
}

func usage(w io.Writer) {
	fmt.Fprintln(w, "usage: rincon forge list")
	fmt.Fprintln(w, "       rincon forge table")
	fmt.Fprintln(w, "       rincon forge json")
	fmt.Fprintln(w, "       rincon forge <key|hostname>")
	fmt.Fprintln(w, "       rincon forge <key> <field>")
	fmt.Fprintln(w, "       rincon forge <key>.<field>")
	fmt.Fprintln(w, "       rincon forge keys.<field>=<value>")
	fmt.Fprintln(w, "       rincon forge enabled")
	fmt.Fprintln(w, "       rincon forge allowed <key|hostname>")
	fmt.Fprintln(w, "       rincon forge enable  <key|hostname>")
	fmt.Fprintln(w, "       rincon forge disable <key|hostname>")
}
