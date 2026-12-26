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
