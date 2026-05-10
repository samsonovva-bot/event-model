package handlers

import (
	"net/http"
	"strings"

	"github.com/julienschmidt/httprouter"
)

func (h *handler) ShowVenues(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	currentUser, err := h.currentUser(r)
	if err != nil {
		h.logger.WithError(err).Warn("failed to load current user from auth cookie")
		http.Redirect(w, r, loginURL, http.StatusSeeOther)
		return
	}

	isAdmin := strings.ToLower(strings.TrimSpace(string(currentUser.Role))) == "admin"
	returnTo := strings.TrimSpace(r.URL.Query().Get("return_to"))

	h.render(w, http.StatusOK, "venues.gohtml", TemplateData{
		Title:          "Площадки",
		Page:           "venues",
		IsAuthorized:   true,
		IsAdmin:        isAdmin,
		CanCreateVenue: true,
		User:           currentUser,
		Form: map[string]string{
			"return_to": returnTo,
		},
	})
}
