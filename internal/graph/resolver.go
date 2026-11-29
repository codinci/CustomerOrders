package graph

import (
	"errors"

	"github.com/vektah/gqlparser/v2/gqlerror"

	"github.com/codinci/customerorders/internal/domain"
	"github.com/codinci/customerorders/internal/store"
)

// ErrNotImplemented is returned by resolvers and helpers that have not been written yet.
var ErrNotImplemented = errors.New("not implemented")

// Resolver is the root dependency of the GraphQL server. It holds no data of
// its own. All state lives behind store.Store, so the resolver is safe for
// concurrent use as long as the store is.
type Resolver struct {
	store store.Store
}

// NewResolver returns a Resolver backed by s.
func NewResolver(s store.Store) *Resolver {
	return &Resolver{store: s}
}

// toGraphQLError maps a domain or store error to the error a client sees.
// This is the only place that decides which errors become GraphQL errors.
func toGraphQLError(err error) error {
	switch {
	case errors.Is(err, domain.ErrValidation):
		return &gqlerror.Error{
			Message: err.Error(),
			Extensions: map[string]any{
				"code": "BAD_USER_INPUT",
			},
		}

	case errors.Is(err, domain.ErrNotFound):
		return &gqlerror.Error{
			Message: err.Error(),
			Extensions: map[string]any{
				"code": "NOT_FOUND",
			},
		}

	default:
		return err
	}
}
