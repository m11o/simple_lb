package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	port := flag.String("port", "8081", "Port to listen on")
	name := flag.String("name", "Backend-1", "Server name")
	flag.Parse()

	hostname, _ := os.Hostname()
	serverInfo := fmt.Sprintf("%s (%s:%s)", *name, hostname, *port)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[%s] Request from %s: %s %s", *name, r.RemoteAddr, r.Method, r.URL.Path)
		fmt.Fprintf(w, "Response from: %s\n", serverInfo)
		fmt.Fprintf(w, "Your IP: %s\n", r.RemoteAddr)
		fmt.Fprintf(w, "Request Path: %s\n", r.URL.Path)
	})

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "OK")
	})

	log.Printf("Starting server [%s] on port %s", *name, *port)
	if err := http.ListenAndServe(":"+*port, nil); err != nil {
		log.Fatal(err)
	}
}
