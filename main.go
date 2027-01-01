package main
import ("bufio"; "fmt"; "os"; "strings")
func main() {
	f, err := os.Open(os.Args[1])
	if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(2) }
	defer f.Close()
	sc, counts := bufio.NewScanner(f), map[string]int{}
	for sc.Scan() {
		l := strings.TrimSpace(sc.Text())
		if l == "" || strings.HasPrefix(l, "#") { continue }
		parts := strings.Split(l, ":")
		if len(parts) > 1 { counts[parts[0]]++ }
	}
	if len(counts) == 0 { fmt.Fprintln(os.Stderr, "no prefixes found"); os.Exit(1) }
}