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
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
)

func TestAddBannedPhone(t *testing.T) {
	// POST
	_, finalize := setupTests(t)
	defer finalize(t)
	e := echo.New()
	h := Handler{}
	h.Setup()
	// Test bad request
	body, err := json.Marshal(types.ModifyBannedPhoneRequest{
		Phone: "3525551478",
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	t.Log("Testing bad request.")
	request := httptest.NewRequest(http.MethodPost, "/blocked/phones/add", strings.NewReader("////"))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response := httptest.NewRecorder()
	c := e.NewContext(request, response)
	if assert.NoError(t, h.AddBannedPhone(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test wrong method
	t.Log("Testing wrong method.")
	request = httptest.NewRequest(http.MethodGet, "/blocked/phones/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddBannedPhone(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test empty request
	t.Log("Testing empty request.")
	request = httptest.NewRequest(http.MethodPost, "/blocked/phones/add", strings.NewReader("{}"))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddBannedPhone(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test wrong content type
	t.Log("Testing wrong content type.")
	request = httptest.NewRequest(http.MethodPost, "/blocked/phones/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMETextHTML)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddBannedPhone(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test non phone number
	t.Log("Testing non phone number.")
	body, err = json.Marshal(types.ModifyBannedPhoneRequest{
		Phone: "invalid phone",
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/blocked/phones/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddBannedPhone(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test too short phone number
	t.Log("Testing too short phone number.")
	body, err = json.Marshal(types.ModifyBannedPhoneRequest{
		Phone: "1234",
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/blocked/phones/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddBannedPhone(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test valid request
	t.Log("Testing valid request.")
	body, err = json.Marshal(types.ModifyBannedPhoneRequest{
		Phone: "3455551234",
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/blocked/phones/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddBannedPhone(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
	}
	phones, err := database.GetBlockedPhones()
	if assert.NoError(t, err) {
		assert.Equal(t, 1, len(phones))
	}
	// Test second valid request
	t.Log("Testing second valid request.")
	body, err = json.Marshal(types.ModifyBannedPhoneRequest{
		Phone: "3455554534",
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/blocked/phones/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddBannedPhone(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
	}
	phones, err = database.GetBlockedPhones()
	if assert.NoError(t, err) {
		assert.Equal(t, 2, len(phones))
	}
	// Test repeat valid request
	t.Log("Testing repeat valid request.")
	body, err = json.Marshal(types.ModifyBannedPhoneRequest{
		Phone: "3455551234",
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/blocked/phones/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddBannedPhone(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
	}
	phones, err = database.GetBlockedPhones()
	if assert.NoError(t, err) {
		assert.Equal(t, 2, len(phones))
	}
}

func TestGetBannedPhones(t *testing.T) {
	// GET
	variables, finalize := setupTests(t)
	defer finalize(t)
	e := echo.New()
	h := Handler{}
	h.Setup()
	// Test wrong method
	t.Log("Testing wrong method.")
	request := httptest.NewRequest(http.MethodPost, "/blocked/phones/get", strings.NewReader(""))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response := httptest.NewRecorder()
	c := e.NewContext(request, response)
	if assert.NoError(t, h.GetBannedPhones(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// The list is every phone that asked not to be contacted, so it needs a write or delete key.
	for _, tc := range []struct {
		name   string
		header string
	}{
		{"no key", ""},
		{"invalid key", "Bearer not-a-valid-key"},
		{"expired key", "Bearer " + variables.knownValues["expired2"]},
		{"read key", "Bearer " + variables.knownValues["read"]},
	} {
		t.Logf("Testing %s.", tc.name)
		request = httptest.NewRequest(http.MethodGet, "/blocked/phones/get", strings.NewReader(""))
		if tc.header != "" {
			request.Header.Set(echo.HeaderAuthorization, tc.header)
		}
		response = httptest.NewRecorder()
		c = e.NewContext(request, response)
		if assert.NoError(t, h.GetBannedPhones(c)) {
			assert.Equal(t, http.StatusUnauthorized, response.Code)
		}
	}
	// Test valid request
	phones := []string{
		"3455554534",
		"3455551234",
	}
	err := database.AddBlockedPhone(phones[0])
	assert.NoError(t, err)
	t.Log("Testing valid request.")
	request = httptest.NewRequest(http.MethodGet, "/blocked/phones/get", strings.NewReader(""))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["write"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetBannedPhones(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetBannedPhonesResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 1, len(resp.Phones))
			assert.Equal(t, phones[0], resp.Phones[0])
		}
	}
	// Test second valid request
	err = database.AddBlockedPhones(phones)
	assert.NoError(t, err)
	request = httptest.NewRequest(http.MethodGet, "/blocked/phones/get", strings.NewReader(""))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["write"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetBannedPhones(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetBannedPhonesResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, len(phones), len(resp.Phones))
			found := 0
			for _, outer := range phones {
				for _, inner := range resp.Phones {
					if outer == inner {
						found += 1
					}
				}
			}
			assert.Equal(t, len(phones), found)
		}
	}
	// Test repeat valid request
	t.Log("Testing repeat valid request.")
	request = httptest.NewRequest(http.MethodGet, "/blocked/phones/get", strings.NewReader(""))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["write"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetBannedPhones(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
	}
	phones, err = database.GetBlockedPhones()
	if assert.NoError(t, err) {
		assert.Equal(t, 2, len(phones))
		var resp types.GetBannedPhonesResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, len(phones), len(resp.Phones))
			found := 0
			for _, outer := range phones {
				for _, inner := range resp.Phones {
					if outer == inner {
						found += 1
					}
				}
			}
			assert.Equal(t, len(phones), found)
		}
	}
}

func TestRemoveBannedPhone(t *testing.T) {
	// POST
	variables, finalize := setupTests(t)
	defer finalize(t)
	e := echo.New()
	h := Handler{}
	h.Setup()
	// Test empty auth header
	t.Log("Testing empty auth header.")
	request := httptest.NewRequest(http.MethodPost, "/r/participants", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response := httptest.NewRecorder()
	c := e.NewContext(request, response)
	if assert.NoError(t, h.RGetParticipants(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid auth header
	t.Log("Testing invalid auth header.")
	request = httptest.NewRequest(http.MethodPost, "/r/participants", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "invalid-bearer-token")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RGetParticipants(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid token
	t.Log("Testing invalid token.")
	request = httptest.NewRequest(http.MethodPost, "/r/participants", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer invalid-bearer-token")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RGetParticipants(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test unknown email
	t.Log("Testing unknown email in token.")
	token, _, err := createTokens("unknown@test.com")
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/participants", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RGetParticipants(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test expired token
	t.Log("Testing expired token.")
	token, _, err = createExpiredTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account := variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/participants", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RGetParticipants(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test not logged in
	t.Log("Testing not logged in.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/participants", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RGetParticipants(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test locked account
	lockAccount(t, variables.accounts[0].Email, e, h)
	t.Log("Testing locked account.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/participants", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RGetParticipants(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	err = unlockAccount(account)
	if err != nil {
		t.Fatalf("Error unlocking account during test: %v", err)
	}
	// Test bad request
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	body, err := json.Marshal(types.ModifyBannedPhoneRequest{
		Phone: "3525551478",
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	t.Log("Testing bad request.")
	request = httptest.NewRequest(http.MethodPost, "/blocked/phones/unblock", strings.NewReader("////"))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RemoveBannedPhone(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test wrong method
	t.Log("Testing wrong method.")
	request = httptest.NewRequest(http.MethodGet, "/blocked/phones/unblock", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RemoveBannedPhone(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test empty request
	t.Log("Testing empty request.")
	request = httptest.NewRequest(http.MethodPost, "/blocked/phones/unblock", strings.NewReader("{}"))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RemoveBannedPhone(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test wrong content type
	t.Log("Testing wrong content type.")
	request = httptest.NewRequest(http.MethodPost, "/blocked/phones/unblock", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMETextHTML)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RemoveBannedPhone(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test non phone number
	t.Log("Testing non phone number.")
	body, err = json.Marshal(types.ModifyBannedPhoneRequest{
		Phone: "invalid phone",
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/blocked/phones/unblock", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RemoveBannedPhone(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test too short phone number
	t.Log("Testing too short phone number.")
	body, err = json.Marshal(types.ModifyBannedPhoneRequest{
		Phone: "1234",
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/blocked/phones/unblock", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RemoveBannedPhone(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test valid request
	err = database.AddBlockedPhones([]string{
		"3455554534",
		"3455551234",
	})
	assert.NoError(t, err)
	t.Log("Testing valid request.")
	body, err = json.Marshal(types.ModifyBannedPhoneRequest{
		Phone: "3455551234",
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/blocked/phones/unblock", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RemoveBannedPhone(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
	}
	phones, err := database.GetBlockedPhones()
	if assert.NoError(t, err) {
		assert.Equal(t, 1, len(phones))
	}
	// Test second valid request
	t.Log("Testing second valid request.")
	body, err = json.Marshal(types.ModifyBannedPhoneRequest{
		Phone: "3455554534",
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/blocked/phones/unblock", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RemoveBannedPhone(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
	}
	phones, err = database.GetBlockedPhones()
	if assert.NoError(t, err) {
		assert.Equal(t, 0, len(phones))
	}
	// Test repeat valid request
	t.Log("Testing repeat valid request.")
	body, err = json.Marshal(types.ModifyBannedPhoneRequest{
		Phone: "3455551234",
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/blocked/phones/unblock", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RemoveBannedPhone(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
	}
	phones, err = database.GetBlockedPhones()
	if assert.NoError(t, err) {
		assert.Equal(t, 0, len(phones))
	}
}

func TestAddBannedEmail(t *testing.T) {
	// POST
	_, finalize := setupTests(t)
	defer finalize(t)
	e := echo.New()
	h := Handler{}
	h.Setup()
	// Test bad request
	body, err := json.Marshal(types.ModifyBannedEmailRequest{
		Email: "admin@test.com",
	})
	if err != nil {
		t.Fatalf("Error encoding request body into jsn object: %v", err)
	}
	t.Log("Testing bad request.")
	request := httptest.NewRequest(http.MethodPost, "/blocked/emails/add", strings.NewReader("////"))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response := httptest.NewRecorder()
	c := e.NewContext(request, response)
	if assert.NoError(t, h.AddBannedEmail(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test wrong method
	t.Log("Testing wrong method.")
	request = httptest.NewRequest(http.MethodGet, "/blocked/emails/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddBannedEmail(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test empty request
	t.Log("Testing empty request.")
	request = httptest.NewRequest(http.MethodPost, "/blocked/emails/add", strings.NewReader("{}"))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddBannedEmail(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test wrong content type
	t.Log("Testing wrong content type.")
	request = httptest.NewRequest(http.MethodPost, "/blocked/emails/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMETextHTML)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddBannedEmail(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test invalid email
	t.Log("Testing invalid email.")
	body, err = json.Marshal(types.ModifyBannedEmailRequest{
		Email: "invalid email",
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/blocked/emails/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddBannedEmail(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test valid request
	t.Log("Testing valid request.")
	body, err = json.Marshal(types.ModifyBannedEmailRequest{
		Email: "test@test.com",
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/blocked/emails/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddBannedEmail(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		// The answer has a token for undoing it.
		var resp types.AddBannedEmailResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.True(t, validResubscribeToken("test@test.com", resp.Token, time.Now()))
			assert.False(t, validResubscribeToken("no2@test.com", resp.Token, time.Now()))
		}
	}
	emails, err := database.GetBlockedEmails()
	if assert.NoError(t, err) {
		assert.Equal(t, 1, len(emails))
	}
	// Test second valid request
	t.Log("Testing second valid request.")
	body, err = json.Marshal(types.ModifyBannedEmailRequest{
		Email: "no2@test.com",
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/blocked/emails/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddBannedEmail(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
	}
	emails, err = database.GetBlockedEmails()
	if assert.NoError(t, err) {
		assert.Equal(t, 2, len(emails))
	}
	// Test repeat valid request
	t.Log("Testing repeat valid request.")
	body, err = json.Marshal(types.ModifyBannedEmailRequest{
		Email: "test@test.com",
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/blocked/emails/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddBannedEmail(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
	}
	emails, err = database.GetBlockedEmails()
	if assert.NoError(t, err) {
		assert.Equal(t, 2, len(emails))
	}
}

func TestGetBannedEmails(t *testing.T) {
	// GET
	variables, finalize := setupTests(t)
	defer finalize(t)
	e := echo.New()
	h := Handler{}
	h.Setup()
	// Test wrong method
	t.Log("Testing wrong method.")
	request := httptest.NewRequest(http.MethodPost, "/blocked/emails/get", strings.NewReader(""))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response := httptest.NewRecorder()
	c := e.NewContext(request, response)
	if assert.NoError(t, h.GetBannedEmails(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// The list is every email that asked not to be contacted, so it needs a write or delete key.
	for _, tc := range []struct {
		name   string
		header string
	}{
		{"no key", ""},
		{"invalid key", "Bearer not-a-valid-key"},
		{"expired key", "Bearer " + variables.knownValues["expired2"]},
		{"read key", "Bearer " + variables.knownValues["read"]},
	} {
		t.Logf("Testing %s.", tc.name)
		request = httptest.NewRequest(http.MethodGet, "/blocked/emails/get", strings.NewReader(""))
		if tc.header != "" {
			request.Header.Set(echo.HeaderAuthorization, tc.header)
		}
		response = httptest.NewRecorder()
		c = e.NewContext(request, response)
		if assert.NoError(t, h.GetBannedEmails(c)) {
			assert.Equal(t, http.StatusUnauthorized, response.Code)
		}
	}
	// Test valid request
	emails := []string{
		"test@test.com",
		"no2@test.com",
	}
	_, err := database.AddBlockedEmail(emails[0])
	assert.NoError(t, err)
	t.Log("Testing valid request.")
	request = httptest.NewRequest(http.MethodGet, "/blocked/emails/get", strings.NewReader(""))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["write"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetBannedEmails(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetBannedEmailsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 1, len(resp.Emails))
			assert.Equal(t, emails[0], resp.Emails[0])
		}
	}
	// Test second valid request
	err = database.AddBlockedEmails(emails)
	assert.NoError(t, err)
	request = httptest.NewRequest(http.MethodGet, "/blocked/emails/get", strings.NewReader(""))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["write"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetBannedEmails(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetBannedEmailsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, len(emails), len(resp.Emails))
			found := 0
			for _, outer := range emails {
				for _, inner := range resp.Emails {
					if outer == inner {
						found += 1
					}
				}
			}
			assert.Equal(t, len(emails), found)
		}
	}
	// Test repeat valid request
	t.Log("Testing repeat valid request.")
	request = httptest.NewRequest(http.MethodGet, "/blocked/emails/get", strings.NewReader(""))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["write"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetBannedEmails(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
	}
	emails, err = database.GetBlockedEmails()
	if assert.NoError(t, err) {
		assert.Equal(t, 2, len(emails))
		var resp types.GetBannedEmailsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, len(emails), len(resp.Emails))
			found := 0
			for _, outer := range emails {
				for _, inner := range resp.Emails {
					if outer == inner {
						found += 1
					}
				}
			}
			assert.Equal(t, len(emails), found)
		}
	}
}

func TestRemoveBannedEmail(t *testing.T) {
	// POST
	variables, finalize := setupTests(t)
	defer finalize(t)
	e := echo.New()
	h := Handler{}
	h.Setup()
	// Test bad request
	body, err := json.Marshal(types.ModifyBannedEmailRequest{
		Email: "test@test.com",
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	t.Log("Testing bad request.")
	request := httptest.NewRequest(http.MethodPost, "/blocked/emails/unblock", strings.NewReader("////"))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response := httptest.NewRecorder()
	c := e.NewContext(request, response)
	if assert.NoError(t, h.RemoveBannedEmail(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test wrong method
	t.Log("Testing wrong method.")
	request = httptest.NewRequest(http.MethodGet, "/blocked/emails/unblock", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RemoveBannedEmail(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test empty request
	t.Log("Testing empty request.")
	request = httptest.NewRequest(http.MethodPost, "/blocked/emails/unblock", strings.NewReader("{}"))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RemoveBannedEmail(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test wrong content type
	t.Log("Testing wrong content type.")
	request = httptest.NewRequest(http.MethodPost, "/blocked/emails/unblock", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMETextHTML)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RemoveBannedEmail(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test invalid email
	t.Log("Testing invalid email.")
	body, err = json.Marshal(types.ModifyBannedEmailRequest{
		Email: "invalid email",
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/blocked/emails/unblock", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RemoveBannedEmail(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	err = database.AddBlockedEmails([]string{
		"test@test.com",
		"no2@test.com",
	})
	assert.NoError(t, err)
	unblock := func(email, token, header string) int {
		body, err := json.Marshal(types.ModifyBannedEmailRequest{
			Email: email,
			Token: token,
		})
		if err != nil {
			t.Fatalf("Error encoding request body into json object: %v", err)
		}
		request := httptest.NewRequest(http.MethodPost, "/blocked/emails/unblock", strings.NewReader(string(body)))
		request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		if header != "" {
			request.Header.Set(echo.HeaderAuthorization, header)
		}
		response := httptest.NewRecorder()
		assert.NoError(t, h.RemoveBannedEmail(e.NewContext(request, response)))
		return response.Code
	}
	blockedCount := func() int {
		emails, err := database.GetBlockedEmails()
		assert.NoError(t, err)
		return len(emails)
	}
	// Unblocking needs a token from blocking that email, or an admin's write key.
	expires := time.Now().Add(resubscribeWindow).Unix()
	for _, tc := range []struct {
		name   string
		token  string
		header string
	}{
		{"no token", "", ""},
		{"made up token", "12345.abcdef", ""},
		{"another email's token", resubscribeToken("no2@test.com", expires), ""},
		{"expired token", resubscribeToken("test@test.com", time.Now().Add(-time.Minute).Unix()), ""},
		{"changed expiry", strings.Replace(resubscribeToken("test@test.com", expires), fmt.Sprint(expires), fmt.Sprint(expires+1000), 1), ""},
		{"invalid key", "", "Bearer not-a-valid-key"},
		{"read key", "", "Bearer " + variables.knownValues["read"]},
		{"write key that isn't an admin's", "", "Bearer " + variables.knownValues["write2"]},
		{"delete key that isn't an admin's", "", "Bearer " + variables.knownValues["delete2"]},
	} {
		t.Logf("Testing %s.", tc.name)
		assert.Equal(t, http.StatusUnauthorized, unblock("test@test.com", tc.token, tc.header))
		assert.Equal(t, 2, blockedCount())
	}
	t.Log("Testing valid token.")
	assert.Equal(t, http.StatusOK, unblock("test@test.com", resubscribeToken("test@test.com", expires), ""))
	assert.Equal(t, 1, blockedCount())
	t.Log("Testing an admin's write key.")
	assert.Equal(t, http.StatusOK, unblock("no2@test.com", "", "Bearer "+variables.knownValues["write"]))
	assert.Equal(t, 0, blockedCount())
	t.Log("Testing repeat valid request.")
	assert.Equal(t, http.StatusOK, unblock("test@test.com", resubscribeToken("test@test.com", expires), ""))
	assert.Equal(t, 0, blockedCount())
}

func TestBlockingAgainDoesNotUnblock(t *testing.T) {
	_, finalize := setupTests(t)
	defer finalize(t)
	h := Handler{}
	h.Setup()
	e := echo.New()
	send := func(handler echo.HandlerFunc, body types.ModifyBannedEmailRequest) *httptest.ResponseRecorder {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("Error encoding request body into json object: %v", err)
		}
		request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(encoded)))
		request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		response := httptest.NewRecorder()
		assert.NoError(t, handler(e.NewContext(request, response)))
		return response
	}
	token := func(response *httptest.ResponseRecorder) string {
		var resp types.AddBannedEmailResponse
		assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp))
		return resp.Token
	}
	blocked := func(email string) bool {
		emails, err := database.GetBlockedEmails()
		assert.NoError(t, err)
		for _, e := range emails {
			if e == email {
				return true
			}
		}
		return false
	}

	t.Log("Someone unsubscribes.")
	mine := token(send(h.AddBannedEmail, types.ModifyBannedEmailRequest{Email: "Owner@test.com"}))

	t.Log("Someone else blocking the same email gets a token that looks the same but doesn't work.")
	theirs := token(send(h.AddBannedEmail, types.ModifyBannedEmailRequest{Email: "Owner@test.com"}))
	assert.Equal(t, len(mine), len(theirs))
	assert.Equal(t, http.StatusUnauthorized, send(h.RemoveBannedEmail, types.ModifyBannedEmailRequest{Email: "Owner@test.com", Token: theirs}).Code)
	assert.True(t, blocked("Owner@test.com"))

	t.Log("Nor does a token for the same email in another case.")
	other := token(send(h.AddBannedEmail, types.ModifyBannedEmailRequest{Email: "owner@test.com"}))
	assert.Equal(t, http.StatusUnauthorized, send(h.RemoveBannedEmail, types.ModifyBannedEmailRequest{Email: "Owner@test.com", Token: other}).Code)
	assert.True(t, blocked("Owner@test.com"))

	t.Log("The owner's own token still works.")
	assert.Equal(t, http.StatusOK, send(h.RemoveBannedEmail, types.ModifyBannedEmailRequest{Email: "Owner@test.com", Token: mine}).Code)
	assert.False(t, blocked("Owner@test.com"))
}
