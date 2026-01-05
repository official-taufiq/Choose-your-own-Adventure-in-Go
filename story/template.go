package story

import (
	"encoding/json"
	"io"
)

func JsonStory(r io.Reader) (Story, error) {
	decoder := json.NewDecoder(r)
	var s Story
	if err := decoder.Decode(&s); err != nil {
		return nil, err
	}
	return s, nil
}

type Story map[string]Chapter

type Chapter struct {
	Title      string   `json:"title"`
	Paragraphs []string `json:"story"`
	Options    []option `json:"options"`
}

type option struct {
	Text    string `json:"text"`
	Chapter string `json:"arc"`
}
