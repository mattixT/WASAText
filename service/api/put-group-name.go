package api

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"

	"github.com/julienschmidt/httprouter"
	"github.com/mattixT/WASAText/service/api/reqcontext"
)

// setGroupName handles PUT /conversations/:conversationId/name
func (rt *_router) setGroupName(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	convID := ps.ByName("conversationId")
	if convID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// parse body
	type bodyReq struct {
		Name string `json:"name"`
	}
	// decode request body
	var body bodyReq
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	body.Name = strings.TrimSpace(body.Name)

	// validate group name: allow letters, numbers, spaces, underscore and length 3..32
	validName := regexp.MustCompile(`^[A-Za-z0-9 _]{3,32}$`)
	if !validName.MatchString(body.Name) {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// update DB
	if err := rt.db.SetGroupName(convID, GetUserID(r), body.Name); err != nil {
		// hidden as 404 when not group or not a member
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// success message response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(struct {
		Message string `json:"message"`
	}{Message: "Group name successfully updated"})
}
