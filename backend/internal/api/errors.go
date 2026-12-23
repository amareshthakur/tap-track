package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// errorBody is the JSON shape of every error the API sends:
//
//	{"error": {"code": "not_found", "message": "the requested resource could not be found"}}
//
// Code is for programs (the ESP32 firmware, the frontend).
// It never changes, so programs can safely check it.
// Message is for people. Its wording may change at any time.
type errorBody struct {
	Error errorDetail `json:"error"`
}

// errorDetail holds the code and message inside errorBody.
// Fields is only set for validation errors (422). It maps each bad
// field to what is wrong with it, for example {"name": "must not be empty"}.
type errorDetail struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

// msgInternal is the only message a client sees for a 500 error.
// The real error goes to our log, never to the client.
const msgInternal = "the server encountered a problem and could not process your request"

// errorResponse writes an error in the standard shape and stops the
// handler chain, so no later middleware or handler writes a second
// response.
// Use it only for 4xx and 5xx statuses.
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

// notFound answers a request for something we do not have (status 404):
// an unknown path, or an id that matches no row.
func (a *API) notFound(c *gin.Context) {
	errorResponse(c, http.StatusNotFound, "not_found", "the requested resource could not be found")
}

// methodNotAllowed answers a request that uses a wrong method on a path
// we do have, for example POST on a GET-only path (status 405).
// Gin has already added the Allow header, which lists the methods we accept.
func (a *API) methodNotAllowed(c *gin.Context) {
	errorResponse(c, http.StatusMethodNotAllowed, "method_not_allowed", "the "+c.Request.Method+" method is not supported for this resource")
}

// badRequest answers a body we could not read as JSON (status 400).
// The message comes from readJSON and only describes the client's own
// input, so it is safe to send back.
func (a *API) badRequest(c *gin.Context, err error) {
	errorResponse(c, http.StatusBadRequest, "bad_request", err.Error())
}

// failedValidation answers valid JSON with bad values (status 422).
// fields says what is wrong with each field.
func (a *API) failedValidation(c *gin.Context, fields map[string]string) {
	c.AbortWithStatusJSON(http.StatusUnprocessableEntity, errorBody{
		Error: errorDetail{
			Code:    "validation_failed",
			Message: "some fields are invalid",
			Fields:  fields,
		},
	})
}

// conflict answers a request that clashes with data we already have
// (status 409), for example a duplicate name.
func (a *API) conflict(c *gin.Context, code, message string) {
	errorResponse(c, http.StatusConflict, code, message)
}
