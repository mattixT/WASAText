package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/julienschmidt/httprouter"
	"github.com/mattixT/WASAText/service/api/reqcontext"
)

// createConversation handles POST /conversations
func (rt *_router) createConversation(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	userID := GetUserID(r)

	// parse request body
	var req struct {
		Kind          string   `json:"kind"`
		TargetUserId  string   `json:"targetUserId,omitempty"`
		GroupName     string   `json:"groupName,omitempty"`
		MemberUserIds []string `json:"memberUserIds,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	var convID string
	var err error

	switch req.Kind {
	case "direct":
		// validate targetUserId is provided
		if req.TargetUserId == "" {
			http.Error(w, "targetUserId required for direct chat", http.StatusBadRequest)
			return
		}

		// extract numeric ID from "u_123" format
		var targetID int
		if _, err := fmt.Sscanf(req.TargetUserId, "u_%d", &targetID); err != nil {
			http.Error(w, "Invalid targetUserId format", http.StatusBadRequest)
			return
		}

		// create direct conversation
		convID, err = rt.db.CreateDirectConversation(userID, targetID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				http.Error(w, "Target user not found", http.StatusNotFound)
				return
			}
			ctx.Logger.WithError(err).Error("createConversation: failed to create direct conversation")
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

	case "group":
		// validate groupName is provided
		if req.GroupName == "" {
			http.Error(w, "groupName required for group chat", http.StatusBadRequest)
			return
		}

		// convert member IDs from "u_123" format to int
		memberIDs := make([]int, 0, len(req.MemberUserIds))
		for _, idStr := range req.MemberUserIds {
			var id int
			if _, err := fmt.Sscanf(idStr, "u_%d", &id); err == nil {
				memberIDs = append(memberIDs, id)
			} else {
				// Skip invalid IDs
				ctx.Logger.Warn("invalid member ID format: ", idStr)
			}
		}

		// create group conversation
		convID, err = rt.db.CreateGroupConversation(userID, req.GroupName, memberIDs)
		if err != nil {
			ctx.Logger.WithError(err).Error("createConversation: failed to create group conversation")
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

	default:
		http.Error(w, "kind must be 'direct' or 'group'", http.StatusBadRequest)
		return
	}

	// fetch the conversation summary to return
	convSummary, err := rt.db.GetConversationSummary(convID, userID)
	if err != nil {
		ctx.Logger.WithError(err).Error("createConversation: failed to get conversation summary")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// return 201 Created with conversation summary
	response := map[string]interface{}{
		"conversations": []interface{}{convSummary},
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		ctx.Logger.WithError(err).Error("createConversation: write response error")
	}
}
