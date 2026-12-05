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
	"chronokeep/results/types"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
)

// sendAs calls a handler with a body as the given account, logged in.
func sendAs(t *testing.T, handler echo.HandlerFunc, account types.Account, body interface{}) *httptest.ResponseRecorder {
	token, _, err := createTokens(account.Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	if err := setToken(account, *token); err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(encoded)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response := httptest.NewRecorder()
	if !assert.NoError(t, handler(echo.New().NewContext(request, response))) {
		t.FailNow()
	}
	return response
}

func TestOnlyRegistrationAccountsLink(t *testing.T) {
	variables, finalize := setupTests(t)
	defer finalize(t)
	h := Handler{}
	h.Setup()
	admin := variables.accounts[0]
	free := variables.accounts[1]
	response := sendAs(t, h.LinkAccounts, admin, types.DeleteAccountRequest{Email: free.Email})
	assert.Equal(t, http.StatusBadRequest, response.Code)
	linked, err := database.GetLinkedAccounts(admin.Identifier)
	assert.NoError(t, err)
	assert.Empty(t, linked)

	t.Log("A paid account gets the same answer for an account that isn't a registration account as for one that doesn't exist.")
	paid := variables.accounts[2]
	other := sendAs(t, h.LinkAccounts, paid, types.DeleteAccountRequest{Email: admin.Email})
	missing := sendAs(t, h.LinkAccounts, paid, types.DeleteAccountRequest{Email: "nobody@test.com"})
	assert.Equal(t, http.StatusNotFound, other.Code)
	assert.Equal(t, missing.Code, other.Code)
	assert.Equal(t, missing.Body.String(), other.Body.String())
	linked, err = database.GetLinkedAccounts(paid.Identifier)
	assert.NoError(t, err)
	assert.Empty(t, linked)
}

func TestAddLinkedAccount(t *testing.T) {
	variables, finalize := setupTests(t)
	defer finalize(t)
	h := Handler{}
	h.Setup()
	paid := variables.accounts[2]
	request := types.AddLinkedAccountRequest{Name: "Helper", Email: "helper@test.com", Password: "password"}

	t.Log("Free and registration accounts can't make linked accounts.")
	assert.Equal(t, http.StatusUnauthorized, sendAs(t, h.AddLinkedAccount, variables.accounts[1], request).Code)
	assert.Equal(t, http.StatusUnauthorized, sendAs(t, h.AddLinkedAccount, variables.accounts[3], request).Code)

	t.Log("A paid account makes a registration account linked to it.")
	response := sendAs(t, h.AddLinkedAccount, paid, request)
	if assert.Equal(t, http.StatusOK, response.Code) {
		var resp types.ModifyAccountResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, "helper@test.com", resp.Account.Email)
			assert.Equal(t, "registration", resp.Account.Type)
		}
	}
	added, ok := fake().only["helper@test.com"]
	if assert.True(t, ok, "added to the accounts api") {
		assert.Equal(t, "user", added.Type)
		assert.Equal(t, map[string]string{"results": "registration"}, added.Access)
	}
	linked, err := database.GetLinkedAccounts(paid.Identifier)
	if assert.NoError(t, err) && assert.Len(t, linked, 1) {
		assert.Equal(t, "helper@test.com", linked[0].Email)
	}

	t.Log("An email that's taken, a short password, or a bad email is refused.")
	assert.Equal(t, http.StatusConflict, sendAs(t, h.AddLinkedAccount, paid, request).Code)
	assert.Equal(t, http.StatusConflict, sendAs(t, h.AddLinkedAccount, paid, types.AddLinkedAccountRequest{Name: "Taken", Email: variables.accounts[1].Email, Password: "password"}).Code)
	assert.Equal(t, http.StatusBadRequest, sendAs(t, h.AddLinkedAccount, paid, types.AddLinkedAccountRequest{Name: "Short", Email: "short@test.com", Password: "short"}).Code)
	assert.Equal(t, http.StatusBadRequest, sendAs(t, h.AddLinkedAccount, paid, types.AddLinkedAccountRequest{Name: "Bad", Email: "not an email", Password: "password"}).Code)

	t.Log("Admins can make them too.")
	assert.Equal(t, http.StatusOK, sendAs(t, h.AddLinkedAccount, variables.accounts[0], types.AddLinkedAccountRequest{Name: "Admin Helper", Email: "adminhelper@test.com", Password: "password"}).Code)
}

func TestGetAccountLinks(t *testing.T) {
	variables, finalize := setupTests(t)
	defer finalize(t)
	h := Handler{}
	h.Setup()
	assert.NoError(t, database.LinkAccounts(variables.accounts[2], variables.accounts[3]))
	assert.NoError(t, database.LinkAccounts(variables.accounts[0], variables.accounts[4]))

	t.Log("Only admins can see every link.")
	assert.Equal(t, http.StatusUnauthorized, sendAs(t, h.GetAccountLinks, variables.accounts[2], nil).Code)
	response := sendAs(t, h.GetAccountLinks, variables.accounts[0], nil)
	if assert.Equal(t, http.StatusOK, response.Code) {
		var resp types.GetAccountLinksResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.ElementsMatch(t, []types.AccountLink{
				{Main: variables.accounts[2].Email, Sub: variables.accounts[3].Email},
				{Main: variables.accounts[0].Email, Sub: variables.accounts[4].Email},
			}, resp.Links)
		}
	}
}
