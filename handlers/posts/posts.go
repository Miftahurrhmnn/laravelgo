package posts

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Posts struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

type NewPost struct {
	Title 	string `json:"title"`
	Body 	string `json:"body"`
}

func (f *NewPost) Rules() validation.Rules {
	return validation.For(f, 
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Required),
	)
}

func Index(r *web.Request) *web.Response {
	_ = r

	items := []Posts{
		{ID: 1, Title: "Belajar Laravel Go", Body: "Mulai dari handlers dulu."},
	}

	return inertia.Render("Posts/Index", inertia.Props{
		"posts": items,
	})
}