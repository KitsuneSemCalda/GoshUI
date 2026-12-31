// Command examples is a small Gosh application built with GoshUI. Run it with
// "mise run example".
package main

import (
	"flag"
	"log"
	"net"
	"net/http"
	"time"
)

func main() {
	address := flag.String("addr", "127.0.0.1:8080", "address of the presentation server")
	flag.Parse()

	// The logic API listens on its own port, as it would on its own machine.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	go func() { log.Fatal(serve(logicAPI()).Serve(listener)) }()

	server := serve(newServer(newClient("http://" + listener.Addr().String())))
	server.Addr = *address
	log.Printf("open http://%s", *address)
	log.Fatal(server.ListenAndServe())
}

func serve(handler http.Handler) *http.Server {
	return &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    64 << 10,
	}
}
