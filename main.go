package main

import (
	"flag"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"

	"github.com/official-taufiq/Choose-your-own-adventure-in-Go/story"
)

func main() {
	mux := http.NewServeMux()
	port := flag.Int("port", 3000, "local host port")
	filename := flag.String("filename", "default.json", "your json file")
	flag.Parse()
	f, err := os.Open(*filename)
	if err != nil {
		panic(err)
	}
	newStory, err := story.JsonStory(f)
	if err != nil {
		panic(err)
	}

	cfg := story.Config{
		S: newStory,
		T: getTmpl(), // Pass nil for default template
		P: pathFn,    // Pass nil for default path
	}

	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	mux.HandleFunc("/", cfg.HandleMain)

	fmt.Printf("Starting the server on port: %d\n", *port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", *port), mux))
}

func pathFn(r *http.Request) string {
	path := r.URL.Path
	if path == "" || path == "/" { // modify it to fit your custom path
		path = "/intro"
	}
	return path[1:]
}

func getTmpl() *template.Template {
	return template.Must(template.ParseFiles("custom.html")) //Pass in your custom template file here
}
