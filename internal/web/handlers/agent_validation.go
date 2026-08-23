package handlers

import (
	"regexp"
	"strings"

	"github.com/freitaseric/aresta/ui/pages"
)

var agentSlugPattern = regexp.MustCompile(
	`^[a-z0-9]+(?:-[a-z0-9]+)*$`,
)

func validateAgentForm(
	form pages.AgentForm,
) pages.AgentForm {
	form.Name = strings.TrimSpace(
		form.Name,
	)

	form.Slug = strings.TrimSpace(
		form.Slug,
	)

	form.Description = strings.TrimSpace(
		form.Description,
	)

	if form.Name == "" {
		form.Errors.Name =
			"Agent name is required."
	} else if len(form.Name) > 120 {
		form.Errors.Name =
			"Name must be at most 120 characters."
	}

	if form.Slug == "" {
		form.Errors.Slug =
			"Slug is required."
	} else if len(form.Slug) > 120 {
		form.Errors.Slug =
			"Slug must be at most 120 characters."
	} else if !agentSlugPattern.MatchString(
		form.Slug,
	) {
		form.Errors.Slug =
			"Use only lowercase letters, numbers, and hyphens."
	}

	if len(form.Description) > 1000 {
		form.Errors.Description =
			"Description must be at most 1000 characters."
	}

	return form
}
