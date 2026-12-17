package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// One Error Shape
// errorBody is the JSON shape of every error the API sends

/*
{
   "error":{
      "code":"not_found",
      "message":"the requested resources could not be found"
   }
}
*/

// Code is for programs (the ESP32 firmware, the frontend).
// It never changes, so programs can safely check it.
// Message is for people. Its wording may change at any time.

type errorBody struct {
	Error errorDetail `json:"error"`
}

// errorDetail holds the code and message inside errorBody
type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// msgInternal is the only message a client sees for a 500 error.
// The real error goes to our log, never to the client.
const msgInternal = "the server encountered a problem and could not process your request"

// errorResponse writes an error in the standard shape and stops the
// handler chain, so no later middleware or handler writes a second
// response.
// Use it only for 4xx and 5xx statuses.

// errorResponse sends an error as JSON and stops here,
// so nothing else can send a second response.
// Use it only for errors (4xx and 5xx).
func errorResponse(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, errorBody{
		Error: errorDetail{Code: code, Message: message},
	})
}

// serverError handles unexpected errors (status 500).
// It writes the full error to our log so we can fix it,
// but sends the client only a short, safe message.
// The client never sees internal details (SQL, file paths or stack traces)
// because attackers could use them.
func (a *API) serverError(c *gin.Context, err error) {
	a.logger.Error("internal server error",
		"error", err,
		"method", c.Request.Method,
		"path", c.Request.URL.Path,
	)
	errorResponse(c, http.StatusInternalServerError, "internal_error", msgInternal)
}

// notFound answers as request for a path we do not have (status 404)
func (a *API) notFound(c *gin.Context) {
	errorResponse(c, http.StatusNotFound, "not_found", "the requested resources could not be found")
}

// methosNotAllowed ansers a request that uses a wrong method on a apth we do have, for example POST on a GET-only path (status 405).
// Gin has already added the Allow header, which lists the methods we accept.
func (a *API) methodNotAllowed(c *gin.Context) {
	errorResponse(c, http.StatusMethodNotAllowed, "method_not_allowed", "the "+c.Request.Method+" method is not supported for this resources")
}
