package pages

type AgentListItem struct {
	Name        string
	Slug        string
	Description string
	Status      string
}

type AgentForm struct {
	Name        string
	Slug        string
	Description string
	Errors      AgentFormErrors
}

type AgentFormErrors struct {
	Name        string
	Slug        string
	Description string
	General     string
}

func (f AgentForm) HasErrors() bool {
	return f.Errors.Name != "" || f.Errors.Slug != "" || f.Errors.Description != "" || f.Errors.General != ""
}
