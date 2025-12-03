package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/julienschmidt/httprouter"
	"github.com/mattixT/WASAText/service/api/reqcontext"
)

// commentMessage handles POST /messages/:messageId/reactions
func (rt *_router) commentMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	// extract messageId from path parameters
	messageID := ps.ByName("messageId")
	if messageID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// parse JSON body to get emoji
	var reqBody struct {
		Emoji string `json:"emoji"`
	}
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	defer func() { _ = r.Body.Close() }()

	// validate emoji (must not be empty)
	if strings.TrimSpace(reqBody.Emoji) == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// call database method to add the reaction (userID from request context)
	reaction, err := rt.db.AddReaction(messageID, GetUserID(r), reqBody.Emoji)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// message not found or user doesn't have access to it
			w.WriteHeader(http.StatusNotFound)
			return
		}
		// Internal server error
		ctx.Logger.WithError(err).Error("error adding reaction")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// return 201 Created with the new reaction
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(reaction)
}
