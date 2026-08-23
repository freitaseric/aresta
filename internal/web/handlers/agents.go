package handlers

import (
	"errors"
	"net/http"

	db "github.com/freitaseric/aresta/internal/database/db"
	"github.com/freitaseric/aresta/ui/pages"
	"github.com/jackc/pgx/v5/pgconn"
)

type AgentsHandler struct {
	queries *db.Queries
}

func NewAgentsHandler(
	queries *db.Queries,
) *AgentsHandler {
	return &AgentsHandler{
		queries: queries,
	}
}

func (h *AgentsHandler) Index(
	w http.ResponseWriter,
	r *http.Request,
) {
	agents, err := h.listAgents(r)
	if err != nil {
		http.Error(
			w,
			"failed to load agents",
			http.StatusInternalServerError,
		)

		return
	}

	component := pages.Agents(agents)

	if err := component.Render(
		r.Context(),
		w,
	); err != nil {
		http.Error(
			w,
			"failed to render page",
			http.StatusInternalServerError,
		)
	}
}

func (h *AgentsHandler) listAgents(
	r *http.Request,
) ([]pages.AgentListItem, error) {
	agents, err := h.queries.ListAgents(
		r.Context(),
	)
	if err != nil {
		return nil, err
	}

	items := make(
		[]pages.AgentListItem,
		0,
		len(agents),
	)

	for _, agent := range agents {
		items = append(
			items,
			pages.AgentListItem{
				Name:        agent.Name,
				Slug:        agent.Slug,
				Description: agent.Description,
				Status:      agent.Status,
			},
		)
	}

	return items, nil
}

func (h *AgentsHandler) New(
	w http.ResponseWriter,
	r *http.Request,
) {
	component := pages.AgentCreateForm(
		pages.AgentForm{},
	)

	if err := component.Render(
		r.Context(),
		w,
	); err != nil {
		http.Error(
			w,
			"failed to render form",
			http.StatusInternalServerError,
		)
	}
}

func (h *AgentsHandler) CloseNew(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set(
		"Content-Type",
		"text/html; charset=utf-8",
	)

	w.WriteHeader(http.StatusOK)
}

func (h *AgentsHandler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	if err := r.ParseForm(); err != nil {
		http.Error(
			w,
			"invalid form",
			http.StatusBadRequest,
		)

		return
	}

	form := pages.AgentForm{
		Name: r.FormValue("name"),

		Slug: r.FormValue("slug"),

		Description: r.FormValue("description"),
	}

	form = validateAgentForm(form)

	if form.HasErrors() {
		h.renderWorkspace(
			w,
			r,
			&form,
			http.StatusUnprocessableEntity,
		)

		return
	}

	_, err := h.queries.CreateAgent(
		r.Context(),
		db.CreateAgentParams{
			Name: form.Name,

			Slug: form.Slug,

			Description: form.Description,
		},
	)

	if err != nil {
		if isUniqueViolation(err) {
			form.Errors.Slug =
				"An agent with this slug already exists."

			h.renderWorkspace(
				w,
				r,
				&form,
				http.StatusUnprocessableEntity,
			)

			return
		}

		http.Error(
			w,
			"failed to create agent",
			http.StatusInternalServerError,
		)

		return
	}

	h.renderWorkspace(
		w,
		r,
		nil,
		http.StatusCreated,
	)
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		return false
	}

	return pgErr.Code == "23505"
}

func (h *AgentsHandler) renderWorkspace(
	w http.ResponseWriter,
	r *http.Request,
	form *pages.AgentForm,
	status int,
) {
	items, err := h.listAgents(r)
	if err != nil {
		http.Error(
			w,
			"failed to load agents",
			http.StatusInternalServerError,
		)

		return
	}

	w.WriteHeader(status)

	component := pages.AgentsWorkspace(
		items,
		form,
	)

	if err := component.Render(
		r.Context(),
		w,
	); err != nil {
		http.Error(
			w,
			"failed to render workspace",
			http.StatusInternalServerError,
		)
	}
}
