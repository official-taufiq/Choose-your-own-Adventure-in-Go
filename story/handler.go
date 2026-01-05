package story

import (
	"fmt"
	"html/template"
	"net/http"
)

type Config struct {
	S Story
	T *template.Template
	P func(r *http.Request) string
}

func (cfg Config) HandleMain(w http.ResponseWriter, r *http.Request) {

	tmpl := template.Must(template.ParseFiles("index.html"))
	if cfg.T == nil {
		cfg.T = tmpl
	}
	var url string

	if cfg.P == nil {
		url = r.URL.Path
		if url == "" || url == "/" {
			url = "/intro"
		}
		url = url[1:]
	} else {
		url = cfg.P(r)
	}

	if chapter, ok := cfg.S[url]; ok {
		if err := cfg.T.Execute(w, chapter); err != nil {
			fmt.Printf("%v\n", err)
			http.Error(w, "Something went wrong", http.StatusInternalServerError)
		}
		return
	}
	http.Error(w, "Chapter not found.", http.StatusNotFound)

}
