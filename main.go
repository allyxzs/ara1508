
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

const agente = "ara1508"
const porta = 15080
const endpoint = "/api/plan"

func health() map[string]any {
	return map[string]any{"ok": true, "agente": agente, "porta": porta}
}

func handle(method, url string, body []byte) (int, string, string) {
	switch {
	case method == "GET" && url == "/":
		return 200, pagina, "text/html"
	case method == "GET" && url == "/api/health":
		b, _ := json.Marshal(health())
		return 200, string(b), "application/json"
	case method == "GET" && url == "/api/demo":
		b, _ := json.Marshal(Demo())
		return 200, string(b), "application/json"
	case method == "POST" && url == endpoint:
		var in Input
		if err := json.Unmarshal(body, &in); err != nil {
			return 400, `{"error":` + strconv(err.Error()) + `}`, "application/json"
		}
		res, err := Analyze(in)
		if err != nil {
			return 400, `{"error":` + strconv(err.Error()) + `}`, "application/json"
		}
		b, _ := json.Marshal(res)
		return 200, string(b), "application/json"
	default:
		return 404, `{"error":"not found"}`, "application/json"
	}
}

func strconv(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func serve() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		status, payload, ctype := handle(r.Method, r.URL.Path, body)
		w.Header().Set("Content-Type", ctype+"; charset=utf-8")
		w.WriteHeader(status)
		fmt.Fprint(w, payload)
	})
	fmt.Printf("ARA 1508 Vacation Pay Planner at http://127.0.0.1:%d (local only)\n", porta)
	if err := http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), mux); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	fail := func(err error) {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1508 1.0.0")
	case "--help", "help":
		fmt.Println("Usage: ara1508 [demo | plan <file.json> | grafico [path] | serve | --version]")
	case "demo":
		b, _ := json.MarshalIndent(Demo(), "", "  ")
		fmt.Println(string(b))
	case "plan":
		if len(args) < 2 {
			fail(fmt.Errorf("usage: ara1508 plan <file.json>"))
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fail(err)
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			fail(err)
		}
		res, err := Analyze(in)
		if err != nil {
			fail(err)
		}
		b, _ := json.MarshalIndent(res, "", "  ")
		fmt.Println(string(b))
	case "grafico":
		svg := buildGrafico(GraficoSeries(), "Vacation Pay Planner", "#2dd4bf")
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fail(err)
			}
		} else {
			fmt.Print(svg)
		}
	case "serve":
		serve()
	default:
		fail(fmt.Errorf("unknown command: %s", cmd))
	}
}
