package api

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"

	"github.com/julienschmidt/httprouter"
	"github.com/mattixT/WASAText/service/api/reqcontext"
)

// doLogin gestisce l'endpoint POST /session
func (rt *_router) doLogin(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {

	// to read arriving JSON
	type LoginRequest struct {
		Name string `json:"name"`
	}

	// for the JSON answer
	type LoginResponse struct {
		Identifier string `json:"identifier"`
	}

	// body parsing
	var req LoginRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		ctx.Logger.WithError(err).Error("Login: invalid JSON body")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// validation of the username
	validName := regexp.MustCompile(`^[A-Za-z0-9_]{3,16}$`)
	if !validName.MatchString(req.Name) {
		ctx.Logger.WithField("username", req.Name).Warn("Login: invalid username format")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	userId, err := rt.db.Login(req.Name)
	if err != nil {
		ctx.Logger.WithError(err).Error("Login: database error")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// numeric ID is sonverted into string to be used as token
	token := strconv.Itoa(userId)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated) // 201 Created

	_ = json.NewEncoder(w).Encode(LoginResponse{
		Identifier: token,
	})
}
