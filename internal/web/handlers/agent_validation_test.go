package handlers

import (
	"testing"

	"github.com/freitaseric/aresta/ui/pages"
)

func TestValidateAgentForm(t *testing.T) {
	form := pages.AgentForm{
		Name: " ",
		Slug: "Meu Agente",
	}

	result := validateAgentForm(form)

	if result.Errors.Name == "" {
		t.Error(
			"expected name validation error",
		)
	}

	if result.Errors.Slug == "" {
		t.Error(
			"expected slug validation error",
		)
	}
}

func TestValidateAgentFormValid(t *testing.T) {
	form := pages.AgentForm{
		Name: "Analisador de Ata",
		Slug: "election-minutes-analyzer",
	}

	result := validateAgentForm(form)

	if result.HasErrors() {
		t.Fatalf(
			"expected valid form, got errors: %+v",
			result.Errors,
		)
	}
}
