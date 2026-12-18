package site

import (
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"path"
)

type Templates struct {
	pages map[string]*template.Template
}

var pageFiles = []string{
	"pages/home.html",
	"pages/projects.html",
	"pages/journey.html",
	"pages/404.html",
}

func LoadTemplates(fsys fs.FS, root string) (*Templates, error) {
	templates := &Templates{pages: make(map[string]*template.Template, len(pageFiles))}
	for _, p := range pageFiles {
		page, err := template.ParseFS(
			fsys,
			path.Join(root, "layouts/*.html"),
			path.Join(root, "partials/*.html"),
			path.Join(root, p),
		)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", p, err)
		}
		templates.pages[path.Base(p)] = page
	}
	return templates, nil
}

func (t *Templates) Execute(w io.Writer, name string, data any) error {
	page, ok := t.pages[name]
	if !ok {
		return fmt.Errorf("unknown page template %q", name)
	}
	return page.ExecuteTemplate(w, "base.html", data)
}
