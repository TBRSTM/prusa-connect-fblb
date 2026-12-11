package app

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/prusa3d/prusa-connect/internal/transport/http/httpapi"
)

// oneAccount holds one local account, and answers not found for any other id.
type oneAccount struct {
	httpapi.Accounts

	id, username string
}

func (a oneAccount) Get(_ context.Context, id string) (httpapi.Account, error) {
	if id != a.id {
		return httpapi.Account{}, errors.New("no account")
	}

	return httpapi.Account{ID: a.id, Username: a.username}, nil
}

// The account id is what the graph names, and the username is what a person
// signed in with and recognises.
func TestAPrincipalIsNamedByItsAccountsUsername(t *testing.T) {
	t.Parallel()

	name := accountUsername(oneAccount{id: "operator", username: "demo"})

	require.Equal(t, "demo", name(t.Context(), "user:operator"))
	require.Empty(t, name(t.Context(), "user:nobody"))
	require.Empty(t, name(t.Context(), "service_account:operator"))
	require.Nil(t, accountUsername(nil))
}
