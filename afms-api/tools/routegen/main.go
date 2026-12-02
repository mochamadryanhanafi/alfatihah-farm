// Command routegen membaca tabel "Indeks endpoint" di docs/endpoints/*.md dan menghasilkan:
//
//   - internal/app/routes_gen.go — registri seluruh endpoint yang didesain (stub 501 sampai diimplementasikan)
//   - docs/ROUTES.md            — indeks gabungan seluruh endpoint
//
// Dokumen endpoint adalah sumber kebenaran; jalankan ulang setiap kali dokumen berubah:
//
//	go run ./tools/routegen
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type route struct {
	Method, Path, Perm, Screen, Handler string
	Idem                                bool
	Doc                                 string
	Line                                int
}

var (
	handlerRe = regexp.MustCompile(`^[a-z][a-z0-9]*\.[A-Z][A-Za-z0-9]*$`)
	permRe    = regexp.MustCompile(`^([a-z_]+\.[a-z_*]+|\*|publik|—)$`)
	pathRe    = regexp.MustCompile(`^/v1(/([a-z0-9-]+|\{[a-zA-Z_]+\}))+$`)
	methods   = map[string]bool{"GET": true, "POST": true, "PATCH": true, "PUT": true, "DELETE": true}
)

func main() {
	root, err := os.Getwd()
	check(err)
	files, err := filepath.Glob(filepath.Join(root, "docs", "endpoints", "*.md"))
	check(err)
	sort.Strings(files)

	var routes []route
	var problems []string
	for _, f := range files {
		rs, ps := parse(f)
		routes = append(routes, rs...)
		problems = append(problems, ps...)
	}

	seen := map[string]route{}
	shape := map[string]route{} // pola tanpa nama parameter, untuk mendeteksi konflik ServeMux
	for _, r := range routes {
		key := r.Method + " " + r.Path
		if prev, dup := seen[key]; dup {
			problems = append(problems, fmt.Sprintf("%s:%d: rute ganda %q (sudah ada di %s:%d)", r.Doc, r.Line, key, prev.Doc, prev.Line))
			continue
		}
		seen[key] = r
		sk := r.Method + " " + regexp.MustCompile(`\{[a-zA-Z_]+\}`).ReplaceAllString(r.Path, "{}")
		if prev, dup := shape[sk]; dup {
			problems = append(problems, fmt.Sprintf("%s:%d: pola %q berbenturan dengan %q (%s:%d) — samakan nama parameter", r.Doc, r.Line, r.Path, prev.Path, prev.Doc, prev.Line))
		}
		shape[sk] = r
	}
	if len(problems) > 0 {
		fmt.Fprintln(os.Stderr, "routegen: indeks endpoint bermasalah:")
		for _, p := range problems {
			fmt.Fprintln(os.Stderr, "  -", p)
		}
		os.Exit(1)
	}

	uniq := make([]route, 0, len(seen))
	for _, r := range seen {
		uniq = append(uniq, r)
	}
	sort.Slice(uniq, func(i, j int) bool {
		if uniq[i].Doc != uniq[j].Doc {
			return uniq[i].Doc < uniq[j].Doc
		}
		if uniq[i].Path != uniq[j].Path {
			return uniq[i].Path < uniq[j].Path
		}
		return uniq[i].Method < uniq[j].Method
	})

	check(os.WriteFile(filepath.Join(root, "internal", "app", "routes_gen.go"), genGo(uniq), 0o644))
	check(os.WriteFile(filepath.Join(root, "docs", "ROUTES.md"), genMD(uniq), 0o644))
	fmt.Printf("routegen: %d endpoint dari %d dokumen\n", len(uniq), len(files))
}

// parse membaca semua tabel yang kepalanya diawali "| Method | Path | Izin | Layar | Handler |".
func parse(file string) (routes []route, problems []string) {
	f, err := os.Open(file)
	check(err)
	defer f.Close()
	doc := filepath.Base(file)
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1<<20), 1<<20)
	in := false
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		cells := splitRow(line)
		if len(cells) >= 5 && cells[0] == "Method" && cells[1] == "Path" && cells[2] == "Izin" && cells[3] == "Layar" && cells[4] == "Handler" {
			in = true
			continue
		}
		if !in {
			continue
		}
		if !strings.HasPrefix(line, "|") {
			in = false
			continue
		}
		if len(cells) > 0 && strings.HasPrefix(cells[0], "---") || len(cells) > 0 && strings.HasPrefix(cells[0], ":--") {
			continue
		}
		if len(cells) < 5 {
			problems = append(problems, fmt.Sprintf("%s:%d: baris indeks kurang kolom", doc, n))
			continue
		}
		r := route{Method: clean(cells[0]), Path: clean(cells[1]), Perm: clean(cells[2]), Screen: clean(cells[3]), Handler: clean(cells[4]), Doc: doc, Line: n}
		if len(cells) > 5 {
			r.Idem = strings.Contains(cells[5], "🔁")
		}
		switch {
		case !methods[r.Method]:
			problems = append(problems, fmt.Sprintf("%s:%d: method %q tidak dikenal", doc, n, r.Method))
		case !pathRe.MatchString(r.Path):
			problems = append(problems, fmt.Sprintf("%s:%d: path %q tidak sesuai pola /v1/kebab-case/{param}", doc, n, r.Path))
		case !permRe.MatchString(r.Perm):
			problems = append(problems, fmt.Sprintf("%s:%d: izin %q harus satu string izin, `publik`, atau `—`", doc, n, r.Perm))
		case !handlerRe.MatchString(r.Handler):
			problems = append(problems, fmt.Sprintf("%s:%d: handler %q harus berbentuk modul.Fungsi", doc, n, r.Handler))
		case r.Idem && r.Method == "GET":
			problems = append(problems, fmt.Sprintf("%s:%d: GET tidak boleh bertanda 🔁", doc, n))
		default:
			routes = append(routes, r)
		}
	}
	check(sc.Err())
	return routes, problems
}

func splitRow(line string) []string {
	if !strings.HasPrefix(line, "|") {
		return nil
	}
	parts := strings.Split(strings.Trim(line, "|"), "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func clean(s string) string { return strings.TrimSpace(strings.ReplaceAll(s, "`", "")) }

func genGo(routes []route) []byte {
	var b bytes.Buffer
	b.WriteString("// Code generated by tools/routegen from docs/endpoints/*.md. DO NOT EDIT.\n\n")
	b.WriteString("package app\n\nimport \"afms-api/internal/platform/httpx\"\n\n")
	b.WriteString("// designedRoutes adalah seluruh endpoint pada desain API.\n")
	b.WriteString("var designedRoutes = []httpx.Route{\n")
	for _, r := range routes {
		fmt.Fprintf(&b, "\t{Method: %q, Path: %q, Permission: %q, Screen: %q, Handler: %q, Idempotent: %v},\n", r.Method, r.Path, r.Perm, r.Screen, r.Handler, r.Idem)
	}
	b.WriteString("}\n")
	out, err := format.Source(b.Bytes())
	check(err)
	return out
}

func genMD(routes []route) []byte {
	var b bytes.Buffer
	b.WriteString("# ROUTES.md — Indeks seluruh endpoint\n\n")
	b.WriteString("> Dihasilkan oleh `go run ./tools/routegen` dari `docs/endpoints/*.md`. Jangan disunting tangan.\n\n")
	fmt.Fprintf(&b, "Jumlah endpoint: **%d**. 🔁 = wajib `Idempotency-Key`.\n", len(routes))
	doc := ""
	for _, r := range routes {
		if r.Doc != doc {
			doc = r.Doc
			fmt.Fprintf(&b, "\n## [%s](endpoints/%s)\n\n| Method | Path | Izin | Layar | Handler | 🔁 |\n|---|---|---|---|---|---|\n", doc, doc)
		}
		idem := ""
		if r.Idem {
			idem = "🔁"
		}
		fmt.Fprintf(&b, "| %s | `%s` | `%s` | %s | `%s` | %s |\n", r.Method, r.Path, r.Perm, r.Screen, r.Handler, idem)
	}
	return b.Bytes()
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "routegen:", err)
		os.Exit(1)
	}
}
