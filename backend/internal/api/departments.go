package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/amareshthakur/tap-track/backend/internal/store"
)

// Messages for the 409 answers about departments.
const (
	msgDepartmentDuplicate = "a department with this name already exists"
	msgDepartmentInUse     = "this department still has programs or teachers; remove them first"
)

// validateDepartment checks a department before it is saved.
// The database has the same rules (CHECK, unique index); checking here
// first gives the client a clear 422 instead of a database error.
func validateDepartment(v *validator, d store.Department) {
	v.check(d.Name != "", "name", "must not be empty")
	v.check(lengthBetween(d.Name, 2, 100), "name", "must be between 2 and 100 characters")
}

// createDepartment handles POST /v1/departments.
func (a *API) createDepartment(c *gin.Context) {
	var input struct {
		Name string `json:"name"`
	}
	if err := readJSON(c, &input); err != nil {
		a.badRequest(c, err)
		return
	}
	d := store.Department{Name: strings.TrimSpace(input.Name)}

	v := newValidator()
	validateDepartment(v, d)

	if !v.valid() {
		a.failedValidation(c, v.errors)
		return
	}
	created, err := a.store.Departments.Insert(c.Request.Context(), d.Name)

	if err != nil {
		if errors.Is(err, store.ErrDuplicate) {
			a.conflict(c, "duplicate", msgDepartmentDuplicate)
			return
		}
		a.serverError(c, err)
		return
	}
	// Location tells the client where the new department lives.
	c.Header("Location", "/v1/departments/"+created.ID)
	c.JSON(http.StatusCreated, gin.H{"department": created})
}

// listDepartments handles GET /v1/departments.
func (a *API) listDepartments(c *gin.Context) {
	departments, err := a.store.Departments.List(c.Request.Context())
	if err != nil {
		a.serverError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"departments": departments})
}

// showDepartment handles GET /v1/departments/:id.
func (a *API) showDepartment(c *gin.Context) {
	id := c.Param("id")
	if !validID(id) {
		a.notFound(c)
		return
	}
	d, err := a.store.Departments.Get(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			a.notFound(c)
			return
		}
		a.serverError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"department": d})
}

// updateDepartment handles PATCH /v1/departments/:id.
// Only the fields present in the body change. A pointer field is nil
// when the client did not send it, so "not sent" and "sent empty" are
// different.
func (a *API) updateDepartment(c *gin.Context) {
	id := c.Param("id")
	if !validID(id) {
		a.notFound(c)
		return
	}
	var input struct {
		Name *string `json:"name"`
	}
	if err := readJSON(c, &input); err != nil {
		a.badRequest(c, err)
		return
	}
	d, err := a.store.Departments.Get(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			a.notFound(c)
			return
		}
		a.serverError(c, err)
		return
	}
	if input.Name != nil {
		d.Name = strings.TrimSpace(*input.Name)
	}
	v := newValidator()
	validateDepartment(v, d)
	if !v.valid() {
		a.failedValidation(c, v.errors)
		return
	}
	updated, err := a.store.Departments.Update(c.Request.Context(), d)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			// Someone deleted it between our Get and Update.
			a.notFound(c)
		case errors.Is(err, store.ErrDuplicate):
			a.conflict(c, "duplicate", msgDepartmentDuplicate)
		default:
			a.serverError(c, err)
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"department": updated})
}

// deleteDepartment handles DELETE /v1/departments/:id.
// It answers 204 No Content: success, and nothing to send back.
func (a *API) deleteDepartment(c *gin.Context) {
	id := c.Param("id")
	if !validID(id) {
		a.notFound(c)
		return
	}
	err := a.store.Departments.Delete(c.Request.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			a.notFound(c)
		case errors.Is(err, store.ErrInUse):
			a.conflict(c, "in_use", msgDepartmentInUse)
		default:
			a.serverError(c, err)
		}
		return
	}
	c.Status(http.StatusNoContent)
}
