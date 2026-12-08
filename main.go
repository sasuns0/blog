package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
)

const usage = `usage:
  go run . build [-base /blog]   generate the site into public/
  go run . serve [-port 8080]    preview locally; rebuilds on every refresh`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}

	switch os.Args[1] {
	case "build":
		fs := flag.NewFlagSet("build", flag.ExitOnError)
		base := fs.String("base", "", `URL path the site is served under, e.g. "/blog"`)
		fs.Parse(os.Args[2:])
		if err := build(outDir, *base); err != nil {
			log.Fatal(err)
		}
		log.Printf("built site into %s/", outDir)

	case "serve":
		fs := flag.NewFlagSet("serve", flag.ExitOnError)
		port := fs.String("port", "8080", "port to listen on")
		fs.Parse(os.Args[2:])
		serve(":" + *port)

	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
}

// serve rebuilds the site before every request, so saving a post and
// refreshing the browser shows the change without restarting.
func serve(addr string) {
	files := http.FileServer(http.Dir(outDir))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if err := build(outDir, ""); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		files.ServeHTTP(w, r)
	})
	log.Printf("previewing at http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
