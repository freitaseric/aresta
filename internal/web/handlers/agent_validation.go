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
			"O nome do agente é obrigatório."
	} else if len(form.Name) > 120 {
		form.Errors.Name =
			"O nome deve ter no máximo 120 caracteres."
	}

	if form.Slug == "" {
		form.Errors.Slug =
			"O slug é obrigatório."
	} else if len(form.Slug) > 120 {
		form.Errors.Slug =
			"O slug deve ter no máximo 120 caracteres."
	} else if !agentSlugPattern.MatchString(
		form.Slug,
	) {
		form.Errors.Slug =
			"Use somente letras minúsculas, números e hífens."
	}

	if len(form.Description) > 1000 {
		form.Errors.Description =
			"A descrição deve ter no máximo 1000 caracteres."
	}

	return form
}
