/*
	UN FILE PER OGNI HANDLER

	Questo file contiene un esempio di handler http che implementa l'interfaccia wrapper definita dal prof
	nel file api-context-free.go.

	Lascia intendere che anche noi dobbiamo implementare tale interfaccia e soprattutto che dobbiamo fare un
	file diverso per ogni nostro handler. Ad esempio, avremo:

		search-users.go (per operationId searchUsers)
		get-user.go (per operationId getUser)
		update-user.go (per operationId updateUser)

	(stessa cosa avviene nel file get-hello-world.go)
	In pratica, questi due file sono due esempi forniti e potrebbero anche essere eliminati.
*/

package api

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
	"github.com/mattixT/WASAText/service/api/reqcontext"
)

// getContextReply is an example of HTTP endpoint that returns "Hello World!" as a plain text. The signature of this
// handler accepts a reqcontext.RequestContext (see httpRouterHandler).
func (rt *_router) getContextReply(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	w.Header().Set("content-type", "text/plain")
	_, _ = w.Write([]byte("Hello World!"))
}
