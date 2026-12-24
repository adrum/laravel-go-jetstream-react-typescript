// Package markdown renders the application's Markdown documents, such as
// its terms of service, as HTML.
package markdown

import (
	"bytes"
	"io/fs"

	"github.com/yuin/goldmark"

	"app/resources"
)

// Render returns the HTML of a document in resources/markdown.
func Render(name string) (string, error) {
	source, err := fs.ReadFile(resources.Markdown, name)
	if err != nil {
		return "", err
	}

	var html bytes.Buffer
	if err := goldmark.Convert(source, &html); err != nil {
		return "", err
	}

	return html.String(), nil
}
