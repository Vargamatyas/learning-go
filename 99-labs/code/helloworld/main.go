package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"runtime"
)

var hostname string
var version string

func HelloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello world from %s running Go version %s!\n", hostname, version)
}

func main() {
	var err error
	hostname, err = os.Hostname()
	if err != nil {
		log.Fatal(err)
	}
	version = runtime.Version()

	http.HandleFunc("/", HelloHandler)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
