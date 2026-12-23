package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// maxBodyBytes is the largest request body we accept: 1 MB.
// A bigger body is refused before it fills our memory.
const maxBodyBytes = 1 << 20

// readJSON decodes the request body into dst. It refuses a body that
// is too big, has unknown fields, has the wrong types, or holds more
// than one JSON value. Its errors are short, clear and safe to send to
// the client.
func readJSON(c *gin.Context, dst any) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)

	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		var syntaxErr *json.SyntaxError
		var typeErr *json.UnmarshalTypeError
		var maxBytesErr *http.MaxBytesError

		switch {
		case errors.As(err, &syntaxErr):
			return fmt.Errorf("body contains badly-formed JSON (at character %d)", syntaxErr.Offset)
		case errors.Is(err, io.ErrUnexpectedEOF):
			return errors.New("body contains badly-formed JSON")
		case errors.As(err, &typeErr):
			if typeErr.Field != "" {
				return fmt.Errorf("body contains the wrong JSON type for field %q", typeErr.Field)
			}
			return fmt.Errorf("body contains the wrong JSON type (at character %d)", typeErr.Offset)
		case errors.Is(err, io.EOF):
			return errors.New("body must not be empty")
		case strings.HasPrefix(err.Error(), "json: unknown field "):
			// encoding/json has no error type for this case, so we read
			// the field name from the message.
			field := strings.TrimPrefix(err.Error(), "json: unknown field ")
			return fmt.Errorf("body contains unknown field %s", field)
		case errors.As(err, &maxBytesErr):
			return fmt.Errorf("body must not be larger than %d bytes", maxBytesErr.Limit)
		default:
			// Anything else (for example a nil dst) is our bug, not
			// the client's. Panic so recoverPanic logs it and sends a 500.
			panic(fmt.Sprintf("readJSON: %v", err))
		}
	}
	// Decode reads one JSON value. Try to read a second one: anything
	// other than io.EOF means the body had extra data after the first.
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("body must only contain a single JSON value")
	}
	return nil
}
