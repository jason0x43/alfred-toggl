package main

import (
	"testing"

	"github.com/jason0x43/go-toggl"
)

func TestProjectSearch(t *testing.T) {
	oldConfig, oldCache := config, cache
	defer func() { config, cache = oldConfig, oldCache }()
	config.TestMode = true
	cache.Account.Projects = []toggl.Project{
		{ID: 1, Name: "Україна", Active: true},
		{ID: 2, Name: "Project", Active: true},
	}

	for _, tc := range []struct{ query, want string }{
		{"укр", "Україна"},
		{"КЇн", "Україна"},
		{"pjt", "Project"},
		{"нк", "нк"}, // No match, offer to create a project.
	} {
		items, err := (ProjectCommand{}).Items(tc.query, "")
		if err != nil {
			t.Fatal(err)
		}
		if len(items) != 1 || items[0].Title != tc.want {
			t.Errorf("search %q: got %+v, want %q", tc.query, items, tc.want)
		}
	}
}
