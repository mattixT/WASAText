package api

import (
	"encoding/json"
	"net/http"

	"github.com/julienschmidt/httprouter"
	"github.com/mattixT/WASAText/service/api/reqcontext"
)

// addToGroup handles POST /conversations/:conversationId/members
func (rt *_router) addToGroup(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	// get conversation ID from path
	convID := ps.ByName("conversationId")
	if convID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// parse request body
	var body struct {
		Usernames []string `json:"usernames"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if len(body.Usernames) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// add members to group conversation
	if err := rt.db.AddMembersToGroup(convID, GetUserID(r), body.Usernames); err != nil {
		// treat missing group or no access as 404 per spec
		w.WriteHeader(http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
