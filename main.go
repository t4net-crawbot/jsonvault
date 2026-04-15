package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

const version = "1.0.0"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	switch cmd {
	case "get":
		cmdGet(args)
	case "set":
		cmdSet(args)
	case "del", "delete":
		cmdDel(args)
	case "keys":
		cmdKeys(args)
	case "pretty":
		cmdPretty(args)
	case "flatten":
		cmdFlatten(args)
	case "stats":
		cmdStats(args)
	case "merge":
		cmdMerge(args)
	case "validate":
		cmdValidate(args)
	case "version", "-v", "--version":
		fmt.Printf("jsonvault %s\n", version)
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", cmd)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Print(`jsonvault - CLI tool for JSON file operations

Usage:
  jsonvault <command> [arguments]

Commands:
  get <file> <path>          Get value at path (e.g. "users.0.name")
  set <file> <path> <value>  Set value at path
  del <file> <path>          Delete key at path
  keys <file> [prefix]       List all keys (optionally filtered)
  pretty <file>              Pretty-print JSON
  flatten <file>             Flatten nested JSON to dot-notation keys
  stats <file>               Show file statistics (size, depth, key count)
  merge <file1> <file2>...   Merge multiple JSON files (last wins)
  validate <file>            Validate JSON syntax

Paths use dot notation: "users.0.name" → root["users"][0]["name"]
Values for set: strings need quotes for spaces. Numbers/bools auto-detected.
`)
}

func readFile(path string) (map[string]interface{}, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("parsing JSON: %w", err)
	}
	return result, nil
}

func readAnyFile(path string) (interface{}, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	var result interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("parsing JSON: %w", err)
	}
	return result, nil
}

func writeFile(path string, data interface{}) error {
	out, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding JSON: %w", err)
	}
	out = append(out, '\n')
	return os.WriteFile(path, out, 0644)
}

func parsePath(p string) []string {
	return strings.Split(p, ".")
}

func navigate(data interface{}, parts []string) (interface{}, bool) {
	current := data
	for _, part := range parts {
		switch v := current.(type) {
		case map[string]interface{}:
			var ok bool
			current, ok = v[part]
			if !ok {
				return nil, false
			}
		case []interface{}:
			idx, err := strconv.Atoi(part)
			if err != nil || idx < 0 || idx >= len(v) {
				return nil, false
			}
			current = v[idx]
		default:
			return nil, false
		}
	}
	return current, true
}

func setNested(data map[string]interface{}, parts []string, value interface{}) error {
	current := interface{}(data)
	parents := make([]interface{}, 0, len(parts))

	for i, part := range parts {
		parents = append(parents, current)
		isLast := i == len(parts)-1

		if isLast {
			switch p := current.(type) {
			case map[string]interface{}:
				p[part] = value
				return nil
			case []interface{}:
				idx, err := strconv.Atoi(part)
				if err != nil || idx < 0 || idx >= len(p) {
					return fmt.Errorf("invalid array index: %s", part)
				}
				p[idx] = value
				return nil
			default:
				return fmt.Errorf("cannot set %q on %T", part, current)
			}
		}

		switch v := current.(type) {
		case map[string]interface{}:
			if next, ok := v[part]; ok {
				current = next
			} else {
				new := make(map[string]interface{})
				v[part] = new
				current = new
			}
		case []interface{}:
			idx, err := strconv.Atoi(part)
			if err != nil || idx < 0 || idx >= len(v) {
				return fmt.Errorf("invalid array index: %s", part)
			}
			current = v[idx]
		default:
			return fmt.Errorf("cannot navigate through %T at part %q", current, part)
		}
	}
	return nil
}

func parseValue(s string) interface{} {
	if s == "true" {
		return true
	}
	if s == "false" {
		return false
	}
	if s == "null" {
		return nil
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f
	}
	return s
}

func cmdGet(args []string) {
	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: jsonvault get <file> <path>")
		os.Exit(1)
	}
	data, err := readFile(args[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	val, ok := navigate(data, parsePath(args[1]))
	if !ok {
		fmt.Fprintln(os.Stderr, "Path not found:", args[1])
		os.Exit(1)
	}
	out, _ := json.MarshalIndent(val, "", "  ")
	fmt.Println(string(out))
}

func cmdSet(args []string) {
	if len(args) < 3 {
		fmt.Fprintln(os.Stderr, "Usage: jsonvault set <file> <path> <value>")
		os.Exit(1)
	}
	data, err := readFile(args[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := setNested(data, parsePath(args[1]), parseValue(args[2])); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := writeFile(args[0], data); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("OK")
}

func cmdDel(args []string) {
	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: jsonvault del <file> <path>")
		os.Exit(1)
	}
	data, err := readFile(args[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	parts := parsePath(args[1])
	if len(parts) == 0 {
		fmt.Fprintln(os.Stderr, "Cannot delete root")
		os.Exit(1)
	}

	parent, ok := navigate(data, parts[:len(parts)-1])
	if !ok {
		fmt.Fprintln(os.Stderr, "Parent path not found")
		os.Exit(1)
	}

	key := parts[len(parts)-1]
	switch p := parent.(type) {
	case map[string]interface{}:
		if _, exists := p[key]; !exists {
			fmt.Fprintln(os.Stderr, "Key not found:", key)
			os.Exit(1)
		}
		delete(p, key)
	case []interface{}:
		idx, err := strconv.Atoi(key)
		if err != nil || idx < 0 || idx >= len(p) {
			fmt.Fprintln(os.Stderr, "Invalid array index:", key)
			os.Exit(1)
		}
		p = append(p[:idx], p[idx+1:]...)
		// need to write back
		pparts := parts[:len(parts)-1]
		if len(pparts) == 0 {
			_ = p // can't replace root
		}
	default:
		fmt.Fprintln(os.Stderr, "Cannot delete from", parent)
		os.Exit(1)
	}

	if err := writeFile(args[0], data); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("OK")
}

func cmdKeys(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Usage: jsonvault keys <file> [prefix]")
		os.Exit(1)
	}
	data, err := readFile(args[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	prefix := ""
	if len(args) > 1 {
		prefix = args[1]
	}

	keys := flattenKeys(data, "")
	sort.Strings(keys)
	for _, k := range keys {
		if prefix == "" || strings.HasPrefix(k, prefix) {
			fmt.Println(k)
		}
	}
}

func flattenKeys(data map[string]interface{}, prefix string) []string {
	var keys []string
	for k, v := range data {
		full := k
		if prefix != "" {
			full = prefix + "." + k
		}
		switch child := v.(type) {
		case map[string]interface{}:
			keys = append(keys, flattenKeys(child, full)...)
		case []interface{}:
			for i, item := range child {
				arrKey := fmt.Sprintf("%s.%d", full, i)
				if m, ok := item.(map[string]interface{}); ok {
					keys = append(keys, flattenKeys(m, arrKey)...)
				} else {
					keys = append(keys, arrKey)
				}
			}
		default:
			keys = append(keys, full)
		}
	}
	return keys
}

func cmdPretty(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Usage: jsonvault pretty <file>")
		os.Exit(1)
	}
	data, err := readAnyFile(args[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	out, _ := json.MarshalIndent(data, "", "  ")
	fmt.Println(string(out))
}

func cmdFlatten(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Usage: jsonvault flatten <file>")
		os.Exit(1)
	}
	data, err := readFile(args[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	flat := make(map[string]interface{})
	doFlatten(data, "", flat)
	out, _ := json.MarshalIndent(flat, "", "  ")
	fmt.Println(string(out))
}

func doFlatten(data map[string]interface{}, prefix string, out map[string]interface{}) {
	for k, v := range data {
		full := k
		if prefix != "" {
			full = prefix + "." + k
		}
		switch child := v.(type) {
		case map[string]interface{}:
			doFlatten(child, full, out)
		default:
			out[full] = v
		}
	}
}

func cmdStats(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Usage: jsonvault stats <file>")
		os.Exit(1)
	}

	info, err := os.Stat(args[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	data, err := readAnyFile(args[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	keys := 0
	depth := 0
	countKeysAndDepth(data, 0, &keys, &depth)

	fmt.Printf("File:      %s\n", args[0])
	fmt.Printf("Size:      %d bytes\n", info.Size())
	fmt.Printf("Modified:  %s\n", info.ModTime().Format(time.RFC3339))
	fmt.Printf("Keys:      %d\n", keys)
	fmt.Printf("Max Depth: %d\n", depth)
	fmt.Printf("Type:      %s\n", typeOf(data))
}

func countKeysAndDepth(data interface{}, currentDepth int, keys *int, maxDepth *int) {
	if currentDepth > *maxDepth {
		*maxDepth = currentDepth
	}
	switch v := data.(type) {
	case map[string]interface{}:
		for _, child := range v {
			*keys++
			countKeysAndDepth(child, currentDepth+1, keys, maxDepth)
		}
	case []interface{}:
		for _, child := range v {
			countKeysAndDepth(child, currentDepth+1, keys, maxDepth)
		}
	}
}

func typeOf(data interface{}) string {
	switch data.(type) {
	case map[string]interface{}:
		return "object"
	case []interface{}:
		return "array"
	case string:
		return "string"
	case float64:
		return "number"
	case bool:
		return "boolean"
	case nil:
		return "null"
	default:
		return fmt.Sprintf("%T", data)
	}
}

func cmdMerge(args []string) {
	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: jsonvault merge <file1> <file2>...")
		os.Exit(1)
	}
	result := make(map[string]interface{})
	for _, path := range args {
		data, err := readFile(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		deepMerge(result, data)
	}
	out, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(out))
}

func deepMerge(target, source map[string]interface{}) {
	for k, v := range source {
		if tv, ok := target[k]; ok {
			if tm, ok := tv.(map[string]interface{}); ok {
				if sm, ok := v.(map[string]interface{}); ok {
					deepMerge(tm, sm)
					continue
				}
			}
		}
		target[k] = v
	}
}

func cmdValidate(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Usage: jsonvault validate <file>")
		os.Exit(1)
	}
	data, err := os.ReadFile(args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: %v\n", err)
		os.Exit(1)
	}
	var v interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: invalid JSON: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("VALID")
}
