package handlers

import "github.com/freitaseric/aresta/ui/pages"

func agentFormDetails(form pages.AgentForm) map[string]string {
	details := make(map[string]string)

	if form.Errors.Name != "" {
		details["name"] = form.Errors.Name
	}

	if form.Errors.Slug != "" {
		details["slug"] = form.Errors.Slug
	}

	if form.Errors.Description != "" {
		details["description"] = form.Errors.Description
	}

	return details
}
