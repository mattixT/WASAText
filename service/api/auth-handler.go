package api

import (
	"context"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
	"github.com/mattixT/WASAText/service/api/reqcontext"
)

// contextKey is a custom type for context keys to avoid collisions
type contextKey string

const userIDKey contextKey = "userID"

func (rt *_router) AuthHandler(next httpRouterHandler) httpRouterHandler {
	return func(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
		// get Authorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			ctx.Logger.Warn("missing Authorization header")
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		// validate user ID from authentication header
		userID, err := strconv.Atoi(authHeader)
		if err != nil || userID <= 0 {
			ctx.Logger.Warn("invalid Authorization header: ", authHeader)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		_, err = rt.db.GetUser(userID)
		if err != nil {
			ctx.Logger.Warn("unauthorized user ID: ", userID)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		
		// Store userID in request context so handlers can retrieve it
		r = r.WithContext(context.WithValue(r.Context(), userIDKey, userID))
		
		// proceed to the next handler
		next(w, r, ps, ctx)
	}
}

// GetUserID extracts the authenticated user ID from the request context.
// Returns 0 if not found (should never happen in protected routes).
func GetUserID(r *http.Request) int {
	if userID, ok := r.Context().Value(userIDKey).(int); ok {
		return userID
	}
	return 0
}