package site

import (
	"bytes"
	"log"
	"net/http"
)

const (
	defaultTitle       = "Deryl Pyo — Web Developer & IT Infrastructure"
	defaultDescription = "Portfolio of Deryl Pyo, a web developer and IT infrastructure specialist building practical websites and reliable systems."
	ogImagePath        = "/public/images/profile/About2.jpg"
)

type PageData struct {
	Title        string
	Description  string
	CanonicalURL string
	OGImage      string
	AppName      string
	Environment  string
	Hero         HeroData
}

type HeroData struct {
	Intro          string
	Descriptor     string
	BackgroundWord string
	About          AboutData
}

type AboutData struct {
	Bio        []string
	Portrait   string
	Experience []ExperienceItem
}

type ExperienceItem struct {
	Organization string
	Role         string
	Period       string
}

func defaultHero() HeroData {
	return HeroData{
		Intro:          "From lines of code to systems that keep everything running.",
		Descriptor:     "Bridging web development and IT infrastructure through practical problem solving.",
		BackgroundWord: "Aut Viam Inveniam Aut Faciam",
		About: AboutData{
			Bio: []string{
				"I'm an Informatics graduate with an interest in building websites and understanding how technology works behind the scenes.",
				"I work across web development and IT support, from building and maintaining websites to troubleshooting computers, networks, and everyday technical issues. I also enjoy finding ways to automate repetitive tasks and make things work a little better.",
				"I'm still learning, experimenting, and taking on new challenges, with a genuine interest in how technology can solve real problems.",
			},
			Portrait: "/public/images/profile/About.webp",
			Experience: []ExperienceItem{
				{Organization: "PT Primadaya Plastisindo Tbk", Role: "IT Support & Web Developer", Period: "September 2026"},
				{Organization: "Lawkey", Role: "Frontend Web Developer", Period: "October 2026"},
			},
		},
	}
}

type Handler struct {
	templates *Templates
	appName   string
	env       string
	baseURL   string
	logger    *log.Logger
}

func NewHandler(t *Templates, appName, env, baseURL string, logger *log.Logger) *Handler {
	return &Handler{templates: t, appName: appName, env: env, baseURL: baseURL, logger: logger}
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		h.notFound(w, r)
		return
	}
	data := PageData{
		Title:       defaultTitle,
		Description: defaultDescription,
		AppName:     h.appName,
		Environment: h.env,
		Hero:        defaultHero(),
	}
	h.render(w, r, http.StatusOK, "home.html", data)
}

func (h *Handler) Projects(w http.ResponseWriter, r *http.Request) {
	data := PageData{
		Title:       "Projects — Deryl Pyo",
		Description: "Selected web development and software projects by Deryl Pyo.",
		AppName:     h.appName,
		Environment: h.env,
	}
	h.render(w, r, http.StatusOK, "projects.html", data)
}

func (h *Handler) Journey(w http.ResponseWriter, r *http.Request) {
	data := PageData{
		Title:       "Journey — Deryl Pyo",
		Description: "The professional and learning journey of Deryl Pyo in web development and IT infrastructure.",
		AppName:     h.appName,
		Environment: h.env,
	}
	h.render(w, r, http.StatusOK, "journey.html", data)
}

func (h *Handler) notFound(w http.ResponseWriter, r *http.Request) {
	data := PageData{
		Title:       "Page not found — Deryl Pyo",
		Description: "The page you are looking for does not exist or has moved.",
		AppName:     h.appName,
		Environment: h.env,
	}
	h.render(w, r, http.StatusNotFound, "404.html", data)
}

func (h *Handler) render(w http.ResponseWriter, r *http.Request, status int, page string, data PageData) {
	if h.baseURL != "" {
		data.OGImage = h.baseURL + ogImagePath
		if status == http.StatusOK {
			data.CanonicalURL = h.baseURL + r.URL.Path
		}
	}

	var body bytes.Buffer
	if err := h.templates.Execute(&body, page, data); err != nil {
		h.logger.Printf("render %s: %v", page, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := w.Write(body.Bytes()); err != nil {
		h.logger.Printf("write %s: %v", page, err)
	}
}
