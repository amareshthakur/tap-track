package api

import (
	"fmt"
	"io"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
)

// recoverPanic catches a panic in any handler that runs after it.
// It logs the panic and sends the client a JSON 500 error.
// Without it, the client would get no answer at all.
func (a *API) recoverPanic() gin.HandlerFunc {
	// io.Discard turns off Gin's own plain-text panic log.
	// We write our own log below with slog, as JSON.
	return gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, recovered any) {
		// Ask the client to close this connection after the response.
		// After a panic we cannot trust its state.
		c.Header("Connection", "close")
		// Log the panic once, with the stack (the list of function calls that led to it).
		// Then send the same safe 500 message as serverError.
		a.logger.Error("panic recovered",
			"panic", fmt.Sprint(recovered),
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			/*
				**A stack trace is the list of functions that were running at the moment of the panic, from the newest call to the oldest, each with its file and line.**

				**Analogy: a stack of plates.** Every time a function calls another, a new plate goes on top:
				```
				findStudent   ← top plate: running right now, panicked at students.go:8
				getStudent    ← called findStudent, at handlers.go:20
				gin.Next      ← called getStudent
				net/http      ← bottom plate: started handling the request
				```
				`debug.Stack()` takes a **photo of that pile** at the moment of the panic. The top shows *where* it broke. Reading downward shows *how we got there*.

				**In one interview-ready sentence:** "A stack trace shows the chain of function calls, with file and line for each, that led to the current point. In recovery we log it so we can find both the line that panicked and the path that reached it."
			*/
			"stack", string(debug.Stack()),
		)
		errorResponse(c, http.StatusInternalServerError,
			"internal_error", msgInternal)
	})
}
