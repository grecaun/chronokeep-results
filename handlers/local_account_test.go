/*
Chronokeep Results - Race Results API
Copyright (C) 2026 James Sentinella

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program.  If not, see <https://www.gnu.org/licenses/>.
 */

package handlers

import (
	"chronokeep/results/auth"
	"chronokeep/results/types"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLocalAccount(t *testing.T) {
	variables, finalize := setupTests(t)
	defer finalize(t)
	existing := variables.accounts[1]

	t.Log("An account from before the accounts API is found by email and tied to it.")
	account, err := localAccount(auth.Account{Identifier: 500, Name: "New Name", Email: existing.Email}, "paid")
	if assert.NoError(t, err) && assert.NotNil(t, account) {
		assert.Equal(t, existing.Identifier, account.Identifier, "same account, so its events and keys stay")
		assert.Equal(t, int64(500), account.AuthIdentifier)
		assert.Equal(t, "New Name", account.Name)
		assert.Equal(t, "paid", account.Type)
	}
	stored, err := database.GetAccountByAuthID(500)
	if assert.NoError(t, err) && assert.NotNil(t, stored) {
		assert.Equal(t, existing.Identifier, stored.Identifier)
		assert.Equal(t, "paid", stored.Type)
	}

	t.Log("Once tied, a changed email in the accounts API is copied over.")
	account, err = localAccount(auth.Account{Identifier: 500, Name: "New Name", Email: "moved@test.com"}, "paid")
	if assert.NoError(t, err) && assert.NotNil(t, account) {
		assert.Equal(t, existing.Identifier, account.Identifier)
		assert.Equal(t, "moved@test.com", account.Email)
	}
	old, err := database.GetAccount(existing.Email)
	assert.NoError(t, err)
	assert.Nil(t, old)

	t.Log("An account results hasn't seen is added.")
	account, err = localAccount(auth.Account{Identifier: 501, Name: "Brand New", Email: "brandnew@test.com"}, "free")
	if assert.NoError(t, err) && assert.NotNil(t, account) {
		assert.NotZero(t, account.Identifier)
		assert.Equal(t, int64(501), account.AuthIdentifier)
		assert.Equal(t, "free", account.Type)
	}
	accounts, err := database.GetAccounts()
	assert.NoError(t, err)
	assert.Len(t, accounts, len(variables.accounts)+1)

	t.Log("An email that another accounts API account still has is refused.")
	fake().only["brandnew@test.com"] = auth.Account{Identifier: 501, Name: "Brand New", Email: "brandnew@test.com"}
	_, err = localAccount(auth.Account{Identifier: 502, Name: "Imposter", Email: "brandnew@test.com"}, "free")
	assert.Error(t, err)
	delete(fake().only, "brandnew@test.com")

	t.Log("An account tied here and deleted here comes back for the same accounts API account.")
	deleted := variables.accounts[2]
	_, err = localAccount(auth.Account{Identifier: 503, Name: deleted.Name, Email: deleted.Email}, deleted.Type)
	assert.NoError(t, err)
	assert.NoError(t, database.DeleteAccount(deleted.Identifier))
	account, err = localAccount(auth.Account{Identifier: 503, Name: deleted.Name, Email: deleted.Email}, deleted.Type)
	if assert.NoError(t, err) && assert.NotNil(t, account) {
		assert.Equal(t, deleted.Identifier, account.Identifier)
		assert.Equal(t, int64(503), account.AuthIdentifier)
	}
}

func TestLocalAccountNeverTakesAnotherAccountsRow(t *testing.T) {
	variables, finalize := setupTests(t)
	defer finalize(t)
	owner := variables.accounts[1]
	events, err := database.GetAccountEvents(owner.Email)
	assert.NoError(t, err)
	assert.NotEmpty(t, events)

	t.Log("An account deleted before the accounts API doesn't come back for a new account with its email.")
	assert.NoError(t, database.DeleteAccount(owner.Identifier))
	account, err := localAccount(auth.Account{Identifier: 600, Name: "Someone Else", Email: owner.Email}, "registration")
	if assert.NoError(t, err) && assert.NotNil(t, account) {
		assert.NotEqual(t, owner.Identifier, account.Identifier)
		assert.Equal(t, owner.Email, account.Email)
	}
	mine, err := database.GetAccountEvents(owner.Email)
	assert.NoError(t, err)
	assert.Empty(t, mine, "the new account doesn't get the old one's events")
	old, err := database.GetAccountByID(owner.Identifier)
	assert.NoError(t, err)
	assert.Nil(t, old, "the old account stays deleted")

	t.Log("A row whose accounts API account is gone gives up its email to a new account with it.")
	tied := variables.accounts[3]
	_, err = localAccount(auth.Account{Identifier: 601, Name: tied.Name, Email: tied.Email}, tied.Type)
	assert.NoError(t, err)
	account, err = localAccount(auth.Account{Identifier: 602, Name: "New Owner", Email: tied.Email}, "free")
	if assert.NoError(t, err) && assert.NotNil(t, account) {
		assert.NotEqual(t, tied.Identifier, account.Identifier)
		assert.Equal(t, int64(602), account.AuthIdentifier)
	}
	released, err := database.GetAccountByID(tied.Identifier)
	if assert.NoError(t, err) && assert.NotNil(t, released) {
		assert.Equal(t, int64(601), released.AuthIdentifier, "the old row still belongs to its account")
		assert.Equal(t, releasedEmail(tied.Identifier), released.Email)
	}

	t.Log("A row whose account changed its email moves to that email.")
	moved := variables.accounts[0]
	_, err = localAccount(auth.Account{Identifier: 603, Name: moved.Name, Email: moved.Email}, moved.Type)
	assert.NoError(t, err)
	fake().only["moved@test.com"] = auth.Account{Identifier: 603, Name: moved.Name, Email: "moved@test.com"}
	account, err = localAccount(auth.Account{Identifier: 604, Name: "Took The Email", Email: moved.Email}, "free")
	if assert.NoError(t, err) && assert.NotNil(t, account) {
		assert.NotEqual(t, moved.Identifier, account.Identifier)
	}
	movedRow, err := database.GetAccountByID(moved.Identifier)
	if assert.NoError(t, err) && assert.NotNil(t, movedRow) {
		assert.Equal(t, "moved@test.com", movedRow.Email)
	}

	t.Log("Emails are matched whatever their case.")
	account, err = localAccount(auth.Account{Identifier: 605, Name: "Upper", Email: "TOOK@TEST.COM"}, "free")
	assert.NoError(t, err)
	_, err = localAccount(auth.Account{Identifier: 605, Name: "Upper", Email: "took@test.com"}, "free")
	assert.NoError(t, err)
	again, err := database.GetAccount("Took@Test.com")
	if assert.NoError(t, err) && assert.NotNil(t, again) && assert.NotNil(t, account) {
		assert.Equal(t, account.Identifier, again.Identifier)
	}
}

func TestAddLinkedAccountDoesNotRestoreDeletedAccount(t *testing.T) {
	variables, finalize := setupTests(t)
	defer finalize(t)
	h := Handler{}
	h.Setup()
	owner := variables.accounts[1]
	assert.NoError(t, database.DeleteAccount(owner.Identifier))
	response := sendAs(t, h.AddLinkedAccount, variables.accounts[2], types.AddLinkedAccountRequest{Name: "Someone", Email: owner.Email, Password: "password"})
	assert.Equal(t, http.StatusOK, response.Code)
	events, err := database.GetAccountEvents(owner.Email)
	assert.NoError(t, err)
	assert.Empty(t, events)
}

func TestFindAccount(t *testing.T) {
	variables, finalize := setupTests(t)
	defer finalize(t)
	f := fake()
	f.only["newreg@test.com"] = auth.Account{Identifier: 600, Name: "New Registration", Email: "newreg@test.com", Type: "user", Access: map[string]string{"results": "registration"}}
	f.only["remoteonly@test.com"] = auth.Account{Identifier: 601, Name: "Remote Only", Email: "remoteonly@test.com", Type: "user", Access: map[string]string{"remote": "free"}}

	account, err := findAccount(variables.accounts[0].Email)
	if assert.NoError(t, err) && assert.NotNil(t, account) {
		assert.Equal(t, variables.accounts[0].Identifier, account.Identifier)
	}
	account, err = findAccount("newreg@test.com")
	if assert.NoError(t, err) && assert.NotNil(t, account) {
		assert.Equal(t, "registration", account.Type)
		assert.Equal(t, int64(600), account.AuthIdentifier)
	}
	account, err = findAccount("remoteonly@test.com")
	assert.NoError(t, err)
	assert.Nil(t, account, "can't use results")
	account, err = findAccount("nobody@test.com")
	assert.NoError(t, err)
	assert.Nil(t, account)
}

func TestVerifyTokenUsesAccountsType(t *testing.T) {
	variables, finalize := setupTests(t)
	defer finalize(t)
	account := variables.accounts[1]
	token, _, err := createTokens(account.Email)
	if !assert.NoError(t, err) {
		return
	}
	assert.NoError(t, setToken(account, *token))
	// The type on results comes from the accounts API each time, so a change there shows at once.
	assert.NoError(t, database.UpdateAccount(types.Account{Identifier: account.Identifier, Name: account.Name, Email: account.Email, Type: "paid"}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+*token)
	verified, err := verifyToken(req)
	if assert.NoError(t, err) && assert.NotNil(t, verified) {
		assert.Equal(t, "paid", verified.Type)
		assert.Equal(t, 1000+account.Identifier, verified.AuthIdentifier)
	}
}
