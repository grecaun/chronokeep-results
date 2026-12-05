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
	"time"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
)

func TestRGetEvents(t *testing.T) {
	// POST, /r/event
	variables, finalize := setupTests(t)
	defer finalize(t)
	e := echo.New()
	h := Handler{}
	// Test empty auth header
	t.Log("Testing empty auth header.")
	request := httptest.NewRequest(http.MethodPost, "/r/event", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response := httptest.NewRecorder()
	c := e.NewContext(request, response)
	if assert.NoError(t, h.RGetEvents(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid auth header
	t.Log("Testing invalid auth header.")
	request = httptest.NewRequest(http.MethodPost, "/r/event", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "invalid-bearer-token")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RGetEvents(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid token
	t.Log("Testing invalid token.")
	request = httptest.NewRequest(http.MethodPost, "/r/event", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer invalid-bearer-token")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RGetEvents(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test unknown email
	t.Log("Testing unknown email in token.")
	token, _, err := createTokens("unknown@test.com")
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/event", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RGetEvents(c)) {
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
	request = httptest.NewRequest(http.MethodPost, "/r/event", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RGetEvents(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test not logged in
	t.Log("Testing not logged in.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/event", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RGetEvents(c)) {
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
	request = httptest.NewRequest(http.MethodPost, "/r/event", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RGetEvents(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	err = unlockAccount(account)
	if err != nil {
		t.Fatalf("Error unlocking account during test: %v", err)
	}
	// test bad request
	t.Log("Testing bad request.")
	request = httptest.NewRequest(http.MethodPost, "/r/event", strings.NewReader(string("////")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RGetEvents(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// test invalid content type
	t.Log("Testing invalid content type.")
	body, err := json.Marshal(types.GetREventsRequest{
		Email: &variables.accounts[0].Email,
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/event", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMETextHTML)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RGetEvents(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// test valid request - self
	t.Log("Testing valid request -- self add.")
	token, _, err = createTokens(variables.accounts[1].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[1]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/event", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RGetEvents(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetEventsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			events, err := database.GetAccountEvents(variables.accounts[1].Identifier)
			if assert.NoError(t, err) {
				assert.Equal(t, len(events), len(resp.Events))
				for _, outer := range events {
					found := false
					for _, inner := range resp.Events {
						if outer.Slug == inner.Slug {
							found = true
							assert.Equal(t, outer.Name, inner.Name)
							assert.Equal(t, outer.AccessRestricted, inner.AccessRestricted)
							assert.Equal(t, outer.ContactEmail, inner.ContactEmail)
							assert.Equal(t, outer.Image, inner.Image)
							assert.Equal(t, outer.Type, inner.Type)
							assert.Equal(t, outer.Website, inner.Website)
							assert.True(t, outer.Equals(&inner))
						}
					}
					assert.True(t, found)
				}
			}
		}
	}
	// test valid request - admin for other
	t.Log("Testing valid request -- admin for other.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	body, err = json.Marshal(types.GetREventsRequest{
		Email: &variables.accounts[1].Email,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/event", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RGetEvents(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetEventsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			events, err := database.GetAccountEvents(variables.accounts[1].Identifier)
			if assert.NoError(t, err) {
				assert.Equal(t, len(events), len(resp.Events))
				for _, outer := range events {
					found := false
					for _, inner := range resp.Events {
						if outer.Slug == inner.Slug {
							found = true
							assert.Equal(t, outer.Name, inner.Name)
							assert.Equal(t, outer.AccessRestricted, inner.AccessRestricted)
							assert.Equal(t, outer.ContactEmail, inner.ContactEmail)
							assert.Equal(t, outer.Image, inner.Image)
							assert.Equal(t, outer.Type, inner.Type)
							assert.Equal(t, outer.Website, inner.Website)
							assert.True(t, outer.Equals(&inner))
						}
					}
					assert.True(t, found)
				}
			}
		}
	}
	// test invalid request - non-admin for other
	t.Log("Testing invalid request -- non-admin for other.")
	token, _, err = createTokens(variables.accounts[2].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[2]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	body, err = json.Marshal(types.GetREventsRequest{
		Email: &variables.accounts[1].Email,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/event", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RGetEvents(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// test unknown email
	t.Log("Testing unknown email.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	email := "unknown@test.com"
	body, err = json.Marshal(types.GetREventsRequest{
		Email: &email,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/event", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RGetEvents(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetEventsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 0, len(resp.Events))
		}
	}
	// test token for wrong account //->//
	t.Log("Test token with embeded email not belonging to account it is attached to.")
	account = variables.accounts[0]
	err = setToken(account, "totally-not-valid-token")
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[1]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/event", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RGetEvents(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
}

func TestRGetEventsWithYears(t *testing.T) {
	// POST, /r/event/years
	variables, finalize := setupTests(t)
	defer finalize(t)
	e := echo.New()
	h := Handler{}
	call := func(email string, body string) *httptest.ResponseRecorder {
		token, _, err := createTokens(email)
		if err != nil {
			t.Fatalf("Error creating test tokens: %v", err)
		}
		for _, account := range variables.accounts {
			if account.Email == email {
				if err := setToken(account, *token); err != nil {
					t.Fatalf("Error updating test tokens: %v", err)
				}
			}
		}
		request := httptest.NewRequest(http.MethodPost, "/r/event/years", strings.NewReader(body))
		request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
		response := httptest.NewRecorder()
		assert.NoError(t, h.RGetEventsWithYears(e.NewContext(request, response)))
		return response
	}
	// matches checks the response has each of the account's events with all of its years
	matches := func(response *httptest.ResponseRecorder, owner types.Account) {
		var resp types.GetEventsWithYearsResponse
		if !assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			return
		}
		events, err := database.GetAccountEvents(owner.Identifier)
		if !assert.NoError(t, err) {
			return
		}
		assert.Equal(t, len(events), len(resp.Events))
		withYears := 0
		for _, event := range events {
			found := false
			for _, inner := range resp.Events {
				if inner.Event.Slug != event.Slug {
					continue
				}
				found = true
				assert.True(t, event.Equals(&inner.Event))
				years, err := database.GetEventYears(event.Slug)
				if assert.NoError(t, err) {
					assert.Equal(t, len(years), len(inner.Years))
					for _, year := range years {
						named := false
						for _, got := range inner.Years {
							if got.Year == year.Year {
								named = true
								assert.True(t, year.DateTime.Equal(got.DateTime))
								assert.Equal(t, year.DaysAllowed, got.DaysAllowed)
								assert.Equal(t, year.RankingType, got.RankingType)
							}
						}
						assert.True(t, named, "year %s of %s", year.Year, event.Slug)
					}
				}
				if len(inner.Years) > 0 {
					withYears++
				}
			}
			assert.True(t, found, "event %s", event.Slug)
		}
		// the test events have years, so this isn't passing on empty lists
		assert.Greater(t, withYears, 0)
	}
	t.Log("Testing no token.")
	request := httptest.NewRequest(http.MethodPost, "/r/event/years", strings.NewReader(""))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response := httptest.NewRecorder()
	if assert.NoError(t, h.RGetEventsWithYears(e.NewContext(request, response))) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	t.Log("Testing bad request.")
	response = call(variables.accounts[1].Email, "////")
	assert.Equal(t, http.StatusBadRequest, response.Code)
	t.Log("Testing valid request -- self.")
	response = call(variables.accounts[1].Email, "")
	if assert.Equal(t, http.StatusOK, response.Code) {
		matches(response, variables.accounts[1])
	}
	t.Log("Testing valid request -- admin for other.")
	body, _ := json.Marshal(types.GetREventsRequest{Email: &variables.accounts[1].Email})
	response = call(variables.accounts[0].Email, string(body))
	if assert.Equal(t, http.StatusOK, response.Code) {
		matches(response, variables.accounts[1])
	}
	t.Log("Testing invalid request -- non-admin for other.")
	response = call(variables.accounts[2].Email, string(body))
	assert.Equal(t, http.StatusUnauthorized, response.Code)
	t.Log("Testing unknown email.")
	email := "unknown@test.com"
	body, _ = json.Marshal(types.GetREventsRequest{Email: &email})
	response = call(variables.accounts[0].Email, string(body))
	if assert.Equal(t, http.StatusOK, response.Code) {
		var resp types.GetEventsWithYearsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Empty(t, resp.Events)
		}
	}
}

func TestRAddEvent(t *testing.T) {
	// POST, /r/event/add
	variables, finalize := setupTests(t)
	defer finalize(t)
	e := echo.New()
	h := Handler{}
	h.Setup()
	// Test empty auth header
	t.Log("Testing empty auth header.")
	request := httptest.NewRequest(http.MethodPost, "/r/event/add", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response := httptest.NewRecorder()
	c := e.NewContext(request, response)
	if assert.NoError(t, h.RAddEvent(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid auth header
	t.Log("Testing invalid auth header.")
	request = httptest.NewRequest(http.MethodPost, "/r/event/add", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "invalid-bearer-token")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RAddEvent(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid token
	t.Log("Testing invalid token.")
	request = httptest.NewRequest(http.MethodPost, "/r/event/add", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer invalid-bearer-token")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RAddEvent(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test unknown email
	t.Log("Testing unknown email in token.")
	token, _, err := createTokens("unknown@test.com")
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/event/add", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RAddEvent(c)) {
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
	request = httptest.NewRequest(http.MethodPost, "/r/event/add", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RAddEvent(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test not logged in
	t.Log("Testing not logged in.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/event/add", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RAddEvent(c)) {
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
	request = httptest.NewRequest(http.MethodPost, "/r/event/add", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RAddEvent(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	err = unlockAccount(account)
	if err != nil {
		t.Fatalf("Error unlocking account during test: %v", err)
	}
	// test empty request
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	t.Log("Testing empty request.")
	request = httptest.NewRequest(http.MethodPost, "/r/event/add", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RAddEvent(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// test bad request
	t.Log("Testing bad request.")
	request = httptest.NewRequest(http.MethodPost, "/r/event/add", strings.NewReader(string("////")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RAddEvent(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// test invalid content type
	t.Log("Testing invalid content type.")
	event := types.Event{
		Name:             "Test Event 3",
		CertificateName:  "An Event",
		Slug:             "event3",
		ContactEmail:     "email@test.com",
		AccessRestricted: false,
		Type:             "distance",
	}
	body, err := json.Marshal(types.AddEventRequest{
		Event: event,
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/event/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMETextHTML)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RAddEvent(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// test valid request - self
	t.Log("Testing valid request -- self add.")
	token, _, err = createTokens(variables.accounts[1].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[1]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	event = types.Event{
		Name:             "Test Event 5",
		CertificateName:  "Another Event",
		Slug:             "event5",
		ContactEmail:     "email@test.com",
		AccessRestricted: false,
		Type:             "distance",
	}
	body, err = json.Marshal(types.AddEventRequest{
		Event: event,
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/event/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RAddEvent(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		nEv, err := database.GetEvent(event.Slug)
		if assert.NoError(t, err) && assert.NotNil(t, nEv) {
			assert.Equal(t, event.Name, nEv.Name)
			assert.Equal(t, event.CertificateName, nEv.CertificateName)
			assert.Equal(t, event.Slug, nEv.Slug)
			assert.Equal(t, event.ContactEmail, nEv.ContactEmail)
			assert.Equal(t, event.AccessRestricted, nEv.AccessRestricted)
			assert.Equal(t, event.Type, nEv.Type)
			assert.Equal(t, event.Website, nEv.Website)
			assert.Equal(t, event.Image, nEv.Image)
			assert.True(t, event.Equals(nEv))
		}
		var resp types.ModifyEventResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, event.Name, resp.Event.Name)
			assert.Equal(t, event.CertificateName, resp.Event.CertificateName)
			assert.Equal(t, event.Slug, resp.Event.Slug)
			assert.Equal(t, event.ContactEmail, resp.Event.ContactEmail)
			assert.Equal(t, event.AccessRestricted, resp.Event.AccessRestricted)
			assert.Equal(t, event.Type, resp.Event.Type)
			assert.Equal(t, event.Website, resp.Event.Website)
			assert.Equal(t, event.Image, resp.Event.Image)
			assert.True(t, event.Equals(&resp.Event))
		}
	}
	// test valid request - admin for other
	t.Log("Testing valid request -- admin for other.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	event = types.Event{
		Name:             "Test Event 6",
		CertificateName:  "6",
		Slug:             "event6",
		ContactEmail:     "email@test.com",
		AccessRestricted: false,
		Type:             "distance",
	}
	body, err = json.Marshal(types.AddEventRequest{
		Email: &variables.accounts[2].Email,
		Event: event,
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/event/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RAddEvent(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		nEv, err := database.GetEvent(event.Slug)
		if assert.NoError(t, err) {
			assert.Equal(t, event.Name, nEv.Name)
			assert.Equal(t, event.CertificateName, nEv.CertificateName)
			assert.Equal(t, event.Slug, nEv.Slug)
			assert.Equal(t, event.ContactEmail, nEv.ContactEmail)
			assert.Equal(t, event.AccessRestricted, nEv.AccessRestricted)
			assert.Equal(t, event.Type, nEv.Type)
			assert.Equal(t, event.Website, nEv.Website)
			assert.Equal(t, event.Image, nEv.Image)
			assert.True(t, event.Equals(nEv))
		}
		var resp types.ModifyEventResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, event.Name, resp.Event.Name)
			assert.Equal(t, event.CertificateName, resp.Event.CertificateName)
			assert.Equal(t, event.Slug, resp.Event.Slug)
			assert.Equal(t, event.ContactEmail, resp.Event.ContactEmail)
			assert.Equal(t, event.AccessRestricted, resp.Event.AccessRestricted)
			assert.Equal(t, event.Type, resp.Event.Type)
			assert.Equal(t, event.Website, resp.Event.Website)
			assert.Equal(t, event.Image, resp.Event.Image)
			assert.True(t, event.Equals(&resp.Event))
		}
	}
	// test duplicate
	t.Log("Testing duplicate entry.")
	request = httptest.NewRequest(http.MethodPost, "/r/event/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RAddEvent(c)) {
		assert.Equal(t, http.StatusInternalServerError, response.Code)
	}
	// test invalid request - non-admin for other
	t.Log("Testing invalid request -- non-admin for other.")
	token, _, err = createTokens(variables.accounts[1].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[1]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	event = types.Event{
		Name:             "Test Event 9",
		Slug:             "event9",
		ContactEmail:     "email@test.com",
		AccessRestricted: false,
		Type:             "distance",
	}
	body, err = json.Marshal(types.AddEventRequest{
		Email: &variables.accounts[2].Email,
		Event: event,
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/event/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RAddEvent(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// test unknown email
	t.Log("Testing unknown email.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	email := "unknown@test.com"
	event = types.Event{
		Name:             "Test Event 4",
		Slug:             "event4",
		ContactEmail:     "email@test.com",
		AccessRestricted: false,
		Type:             "distance",
	}
	body, err = json.Marshal(types.AddEventRequest{
		Email: &email,
		Event: event,
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/event/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RAddEvent(c)) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
	// validation -- invalid slug
	body, err = json.Marshal(types.AddEventRequest{
		Event: types.Event{
			Name:             "Test Event 4",
			Slug:             "event@#$7",
			ContactEmail:     "email@test.com",
			AccessRestricted: false,
			Type:             "distance",
		},
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	t.Log("Testing invalid slug.")
	request = httptest.NewRequest(http.MethodPost, "/r/event/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RAddEvent(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// validation -- no slug
	body, err = json.Marshal(types.AddEventRequest{
		Event: types.Event{
			Name:             "Test Event 4",
			Slug:             "",
			ContactEmail:     "email@test.com",
			AccessRestricted: false,
			Type:             "distance",
		},
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	t.Log("Testing no slug.")
	request = httptest.NewRequest(http.MethodPost, "/r/event/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RAddEvent(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// validation -- invalid name
	body, err = json.Marshal(types.AddEventRequest{
		Event: types.Event{
			Name:             "Test Event@#$ 4",
			Slug:             "event7",
			ContactEmail:     "email@test.com",
			AccessRestricted: false,
			Type:             "distance",
		},
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	t.Log("Testing invalid name.")
	request = httptest.NewRequest(http.MethodPost, "/r/event/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RAddEvent(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// validation -- no name
	body, err = json.Marshal(types.AddEventRequest{
		Event: types.Event{
			Name:             "",
			Slug:             "event7",
			ContactEmail:     "email@test.com",
			AccessRestricted: false,
			Type:             "distance",
		},
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	t.Log("Testing no name.")
	request = httptest.NewRequest(http.MethodPost, "/r/event/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RAddEvent(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// validation -- invalid type
	body, err = json.Marshal(types.AddEventRequest{
		Event: types.Event{
			Name:             "Test Event 4",
			Slug:             "event7",
			ContactEmail:     "email@test.com",
			AccessRestricted: false,
			Type:             "invalid",
		},
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	t.Log("Testing invalid type.")
	request = httptest.NewRequest(http.MethodPost, "/r/event/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RAddEvent(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// validation -- no type
	body, err = json.Marshal(types.AddEventRequest{
		Event: types.Event{
			Name:             "Test Event 4",
			Slug:             "event7",
			ContactEmail:     "email@test.com",
			AccessRestricted: false,
			Type:             "",
		},
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	t.Log("Testing no type.")
	request = httptest.NewRequest(http.MethodPost, "/r/event/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RAddEvent(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// validation -- invalid website
	body, err = json.Marshal(types.AddEventRequest{
		Event: types.Event{
			Name:             "Test Event 4",
			Slug:             "event7",
			ContactEmail:     "email@test.com",
			AccessRestricted: false,
			Type:             "distance",
			Website:          "//231a/a/d/c",
		},
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	t.Log("Testing invalid website.")
	request = httptest.NewRequest(http.MethodPost, "/r/event/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RAddEvent(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// validation -- invalid image
	body, err = json.Marshal(types.AddEventRequest{
		Event: types.Event{
			Name:             "Test Event 4",
			Slug:             "event7",
			ContactEmail:     "email@test.com",
			AccessRestricted: false,
			Type:             "distance",
			Image:            "/asd//a//czza//dda",
		},
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	t.Log("Testing invalid image.")
	request = httptest.NewRequest(http.MethodPost, "/r/event/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RAddEvent(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// validation -- invalid email
	body, err = json.Marshal(types.AddEventRequest{
		Event: types.Event{
			Name:             "Test Event 4",
			Slug:             "event7",
			ContactEmail:     "emailtest.com",
			AccessRestricted: false,
			Type:             "distance",
		},
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	t.Log("Testing invalid email.")
	request = httptest.NewRequest(http.MethodPost, "/r/event/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RAddEvent(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// test token for wrong account //->//
	t.Log("Test token with embeded email not belonging to account it is attached to.")
	account = variables.accounts[0]
	err = setToken(account, "totally-not-valid-token")
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[1]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/event/add", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RAddEvent(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
}

func TestRUpdateEvent(t *testing.T) {
	// PUT, /r/event/update
	variables, finalize := setupTests(t)
	defer finalize(t)
	e := echo.New()
	h := Handler{}
	h.Setup()
	// Test empty auth header
	t.Log("Testing empty auth header.")
	request := httptest.NewRequest(http.MethodPut, "/r/event/update", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response := httptest.NewRecorder()
	c := e.NewContext(request, response)
	if assert.NoError(t, h.RUpdateEvent(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid auth header
	t.Log("Testing invalid auth header.")
	request = httptest.NewRequest(http.MethodPut, "/r/event/update", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "invalid-bearer-token")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RUpdateEvent(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid token
	t.Log("Testing invalid token.")
	request = httptest.NewRequest(http.MethodPut, "/r/event/update", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer invalid-bearer-token")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RUpdateEvent(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test unknown email
	t.Log("Testing unknown email in token.")
	token, _, err := createTokens("unknown@test.com")
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodPut, "/r/event/update", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RUpdateEvent(c)) {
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
	request = httptest.NewRequest(http.MethodPut, "/r/event/update", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RUpdateEvent(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test not logged in
	t.Log("Testing not logged in.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodPut, "/r/event/update", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RUpdateEvent(c)) {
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
	request = httptest.NewRequest(http.MethodPut, "/r/event/update", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RUpdateEvent(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	err = unlockAccount(account)
	if err != nil {
		t.Fatalf("Error unlocking account during test: %v", err)
	}
	// test empty request
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	t.Log("Testing empty request.")
	request = httptest.NewRequest(http.MethodPut, "/r/event/update", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RUpdateEvent(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// test bad request
	t.Log("Testing bad request.")
	request = httptest.NewRequest(http.MethodPut, "/r/event/update", strings.NewReader(string("////")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RUpdateEvent(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// test invalid content type
	t.Log("Testing invalid content type.")
	event := types.Event{
		Name:             "Test Event 3",
		Slug:             "event3",
		ContactEmail:     "email@test.com",
		AccessRestricted: false,
		Type:             "distance",
	}
	body, err := json.Marshal(types.UpdateEventRequest{
		Event: event,
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPut, "/r/event/update", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMETextHTML)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RUpdateEvent(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// test valid request - self
	t.Log("Testing valid request -- self.")
	token, _, err = createTokens(variables.accounts[1].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[1]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	event = types.Event{
		Name:             "Updated Event Title 1",
		CertificateName:  "Updated CertName",
		Slug:             variables.events["event2"].Slug,
		ContactEmail:     "email@test.com",
		AccessRestricted: false,
		Type:             "time",
		Image:            "http://google.com",
		Website:          "http://google.com",
	}
	body, err = json.Marshal(types.UpdateEventRequest{
		Event: event,
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPut, "/r/event/update", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RUpdateEvent(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		nEv, err := database.GetEvent(event.Slug)
		if assert.NoError(t, err) && assert.NotNil(t, nEv) {
			assert.Equal(t, event.Name, nEv.Name)
			assert.Equal(t, event.CertificateName, nEv.CertificateName)
			assert.Equal(t, event.Slug, nEv.Slug)
			assert.Equal(t, event.ContactEmail, nEv.ContactEmail)
			assert.Equal(t, event.AccessRestricted, nEv.AccessRestricted)
			assert.Equal(t, event.Type, nEv.Type)
			assert.Equal(t, event.Website, nEv.Website)
			assert.Equal(t, event.Image, nEv.Image)
			assert.True(t, event.Equals(nEv))
		}
		var resp types.ModifyEventResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, event.Name, resp.Event.Name)
			assert.Equal(t, event.CertificateName, resp.Event.CertificateName)
			assert.Equal(t, event.Slug, resp.Event.Slug)
			assert.Equal(t, event.ContactEmail, resp.Event.ContactEmail)
			assert.Equal(t, event.AccessRestricted, resp.Event.AccessRestricted)
			assert.Equal(t, event.Type, resp.Event.Type)
			assert.Equal(t, event.Image, resp.Event.Image)
			assert.Equal(t, event.Website, resp.Event.Website)
			assert.True(t, event.Equals(&resp.Event))
		}
	}
	// test valid request - admin for other
	t.Log("Testing valid request -- admin for other.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	event = types.Event{
		Name:             "Other Updated Event Title 1",
		CertificateName:  "Other Upd 1",
		Slug:             variables.events["event2"].Slug,
		ContactEmail:     "email2@test.com",
		AccessRestricted: true,
		Type:             "backyardultra",
	}
	body, err = json.Marshal(types.UpdateEventRequest{
		Event: event,
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPut, "/r/event/update", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RUpdateEvent(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		nEv, err := database.GetEvent(event.Slug)
		if assert.NoError(t, err) && assert.NotNil(t, nEv) {
			assert.Equal(t, event.Name, nEv.Name)
			assert.Equal(t, event.CertificateName, nEv.CertificateName)
			assert.Equal(t, event.Slug, nEv.Slug)
			assert.Equal(t, event.ContactEmail, nEv.ContactEmail)
			assert.Equal(t, event.AccessRestricted, nEv.AccessRestricted)
			assert.Equal(t, event.Type, nEv.Type)
			assert.Equal(t, event.Website, nEv.Website)
			assert.Equal(t, event.Image, nEv.Image)
			assert.True(t, event.Equals(nEv))
		}
		var resp types.ModifyEventResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, event.Name, resp.Event.Name)
			assert.Equal(t, event.CertificateName, resp.Event.CertificateName)
			assert.Equal(t, event.Slug, resp.Event.Slug)
			assert.Equal(t, event.ContactEmail, resp.Event.ContactEmail)
			assert.Equal(t, event.AccessRestricted, resp.Event.AccessRestricted)
			assert.Equal(t, event.Type, resp.Event.Type)
			assert.Equal(t, event.Website, resp.Event.Website)
			assert.Equal(t, event.Image, resp.Event.Image)
			assert.True(t, event.Equals(&resp.Event))
		}
	}
	// test invalid request - non-admin for other
	t.Log("Testing invalid request -- non-admin for other.")
	token, _, err = createTokens(variables.accounts[2].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[2]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	event = types.Event{
		Name:             "iOther Updated Event Title 1",
		Slug:             variables.events["event2"].Slug,
		ContactEmail:     "iemail2@test.com",
		AccessRestricted: false,
		Type:             "distance",
	}
	body, err = json.Marshal(types.UpdateEventRequest{
		Event: event,
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPut, "/r/event/update", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RUpdateEvent(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// test unknown event
	t.Log("Testing unknown event.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	event = types.Event{
		Name:             "Test Event 4",
		Slug:             "unknownevent",
		ContactEmail:     "email@test.com",
		AccessRestricted: false,
		Type:             "distance",
	}
	body, err = json.Marshal(types.UpdateEventRequest{
		Event: event,
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPut, "/r/event/update", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RUpdateEvent(c)) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
	// validation -- invalid slug
	body, err = json.Marshal(types.UpdateEventRequest{
		Event: types.Event{
			Name:             "Test Event 4",
			Slug:             "event@#$7",
			ContactEmail:     "email@test.com",
			AccessRestricted: false,
			Type:             "distance",
		},
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	t.Log("Testing invalid slug.")
	request = httptest.NewRequest(http.MethodPut, "/r/event/update", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RUpdateEvent(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// validation -- no slug
	body, err = json.Marshal(types.UpdateEventRequest{
		Event: types.Event{
			Name:             "Test Event 4",
			Slug:             "",
			ContactEmail:     "email@test.com",
			AccessRestricted: false,
			Type:             "distance",
		},
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	t.Log("Testing no slug.")
	request = httptest.NewRequest(http.MethodPut, "/r/event/update", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RUpdateEvent(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// validation -- invalid name
	body, err = json.Marshal(types.UpdateEventRequest{
		Event: types.Event{
			Name:             "Test Event@#$ 4",
			Slug:             "event7",
			ContactEmail:     "email@test.com",
			AccessRestricted: false,
			Type:             "distance",
		},
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	t.Log("Testing invalid name.")
	request = httptest.NewRequest(http.MethodPut, "/r/event/update", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RUpdateEvent(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// validation -- no name
	body, err = json.Marshal(types.UpdateEventRequest{
		Event: types.Event{
			Name:             "",
			Slug:             "event7",
			ContactEmail:     "email@test.com",
			AccessRestricted: false,
			Type:             "distance",
		},
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	t.Log("Testing no name.")
	request = httptest.NewRequest(http.MethodPut, "/r/event/update", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RUpdateEvent(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// validation -- invalid type
	body, err = json.Marshal(types.UpdateEventRequest{
		Event: types.Event{
			Name:             "Test Event 4",
			Slug:             "event7",
			ContactEmail:     "email@test.com",
			AccessRestricted: false,
			Type:             "invalid",
		},
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	t.Log("Testing invalid type.")
	request = httptest.NewRequest(http.MethodPut, "/r/event/update", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RUpdateEvent(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// validation -- no type
	body, err = json.Marshal(types.UpdateEventRequest{
		Event: types.Event{
			Name:             "Test Event 4",
			Slug:             "event7",
			ContactEmail:     "email@test.com",
			AccessRestricted: false,
			Type:             "",
		},
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	t.Log("Testing no type.")
	request = httptest.NewRequest(http.MethodPut, "/r/event/update", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RUpdateEvent(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// validation -- invalid website
	body, err = json.Marshal(types.UpdateEventRequest{
		Event: types.Event{
			Name:             "Test Event 4",
			Slug:             "event7",
			ContactEmail:     "email@test.com",
			AccessRestricted: false,
			Type:             "distance",
			Website:          "//231a/a/d/c",
		},
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	t.Log("Testing invalid website.")
	request = httptest.NewRequest(http.MethodPut, "/r/event/update", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RUpdateEvent(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// validation -- invalid image
	body, err = json.Marshal(types.UpdateEventRequest{
		Event: types.Event{
			Name:             "Test Event 4",
			Slug:             "event7",
			ContactEmail:     "email@test.com",
			AccessRestricted: false,
			Type:             "distance",
			Image:            "/asd//a//czza//dda",
		},
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	t.Log("Testing invalid image.")
	request = httptest.NewRequest(http.MethodPut, "/r/event/update", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RUpdateEvent(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// validation -- invalid email
	body, err = json.Marshal(types.UpdateEventRequest{
		Event: types.Event{
			Name:             "Test Event 4",
			Slug:             "event7",
			ContactEmail:     "emailtest.com",
			AccessRestricted: false,
			Type:             "distance",
		},
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	t.Log("Testing invalid email.")
	request = httptest.NewRequest(http.MethodPut, "/r/event/update", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RUpdateEvent(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// test token for wrong account //->//
	t.Log("Test token with embeded email not belonging to account it is attached to.")
	account = variables.accounts[0]
	err = setToken(account, "totally-not-valid-token")
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[1]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodPut, "/r/event/update", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RUpdateEvent(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
}

func TestRDeleteEvent(t *testing.T) {
	// DELETE, /r/event/delete
	variables, finalize := setupTests(t)
	defer finalize(t)
	e := echo.New()
	h := Handler{}
	// Test empty auth header
	t.Log("Testing empty auth header.")
	request := httptest.NewRequest(http.MethodDelete, "/r/event/delete", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response := httptest.NewRecorder()
	c := e.NewContext(request, response)
	if assert.NoError(t, h.RDeleteEvent(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid auth header
	t.Log("Testing invalid auth header.")
	request = httptest.NewRequest(http.MethodDelete, "/r/event/delete", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "invalid-bearer-token")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RDeleteEvent(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid token
	t.Log("Testing invalid token.")
	request = httptest.NewRequest(http.MethodDelete, "/r/event/delete", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer invalid-bearer-token")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RDeleteEvent(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test unknown email
	t.Log("Testing unknown email in token.")
	token, _, err := createTokens("unknown@test.com")
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodDelete, "/r/event/delete", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RDeleteEvent(c)) {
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
	request = httptest.NewRequest(http.MethodDelete, "/r/event/delete", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RDeleteEvent(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test not logged in
	t.Log("Testing not logged in.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodDelete, "/r/event/delete", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RDeleteEvent(c)) {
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
	request = httptest.NewRequest(http.MethodDelete, "/r/event/delete", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RDeleteEvent(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	err = unlockAccount(account)
	if err != nil {
		t.Fatalf("Error unlocking account during test: %v", err)
	}
	// test empty request
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	t.Log("Testing empty request.")
	request = httptest.NewRequest(http.MethodDelete, "/r/event/delete", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RDeleteEvent(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// test bad request
	t.Log("Testing bad request.")
	request = httptest.NewRequest(http.MethodDelete, "/r/event/delete", strings.NewReader(string("////")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RDeleteEvent(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// test invalid content type
	t.Log("Testing invalid content type.")
	event := types.Event{
		AccountIdentifier: variables.accounts[1].Identifier,
		Name:              "Test Event 3",
		Slug:              "event4",
		ContactEmail:      "email@test.com",
		AccessRestricted:  false,
		Type:              "distance",
	}
	_, err = database.AddEvent(event)
	if err != nil {
		t.Fatalf("Error adding test event: %v", err)
	}
	body, err := json.Marshal(types.DeleteEventRequest{
		Slug: event.Slug,
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodDelete, "/r/event/delete", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMETextHTML)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RDeleteEvent(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// test valid request - self
	t.Log("Testing valid request -- self.")
	token, _, err = createTokens(variables.accounts[1].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[1]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	event = types.Event{
		AccountIdentifier: variables.accounts[1].Identifier,
		Name:              "Test Event 5",
		Slug:              "event5",
		ContactEmail:      "email@test.com",
		AccessRestricted:  false,
		Type:              "distance",
	}
	_, err = database.AddEvent(event)
	if err != nil {
		t.Fatalf("Error adding test event: %v", err)
	}
	body, err = json.Marshal(types.DeleteEventRequest{
		Slug: event.Slug,
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodDelete, "/r/event/delete", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RDeleteEvent(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		nEv, err := database.GetEvent(event.Slug)
		if assert.NoError(t, err) {
			assert.Nil(t, nEv)
		}
	}
	// test valid request - admin for other
	t.Log("Testing valid request -- admin for other.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	event = types.Event{
		AccountIdentifier: variables.accounts[2].Identifier,
		Name:              "Test Event 7",
		Slug:              "event7",
		ContactEmail:      "email@test.com",
		AccessRestricted:  false,
		Type:              "distance",
	}
	_, err = database.AddEvent(event)
	if err != nil {
		t.Fatalf("Error adding test event: %v", err)
	}
	body, err = json.Marshal(types.DeleteEventRequest{
		Slug: event.Slug,
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodDelete, "/r/event/delete", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RDeleteEvent(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		nEv, err := database.GetEvent(event.Slug)
		if assert.NoError(t, err) {
			assert.Nil(t, nEv)
		}
	}
	// test invalid request - non-admin for other
	t.Log("Testing invalid request -- non-admin for other.")
	token, _, err = createTokens(variables.accounts[1].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[1]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	event = types.Event{
		AccountIdentifier: variables.accounts[2].Identifier,
		Name:              "Test Event 9",
		Slug:              "event9",
		ContactEmail:      "email@test.com",
		AccessRestricted:  false,
		Type:              "distance",
	}
	_, err = database.AddEvent(event)
	if err != nil {
		t.Fatalf("Error adding test event: %v", err)
	}
	body, err = json.Marshal(types.DeleteEventRequest{
		Slug: event.Slug,
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodDelete, "/r/event/delete", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RDeleteEvent(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// test unknown event
	t.Log("Testing unknown event.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	body, err = json.Marshal(types.DeleteEventRequest{
		Slug: "unknownevent",
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodDelete, "/r/event/delete", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RDeleteEvent(c)) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
	// test token for wrong account //->//
	t.Log("Test token with embeded email not belonging to account it is attached to.")
	account = variables.accounts[0]
	err = setToken(account, "totally-not-valid-token")
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[1]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodDelete, "/r/event/delete", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.RDeleteEvent(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
}


func TestRegistrationAccountsCannotChangeEvents(t *testing.T) {
	variables, finalize := setupTests(t)
	defer finalize(t)
	h := Handler{}
	h.Setup()
	admin := variables.accounts[0]
	registration := variables.accounts[3]
	assert.Equal(t, "registration", registration.Type)
	newEvent := types.Event{
		Name:             "Registration Event",
		CertificateName:  "An Event",
		Slug:             "regevent",
		ContactEmail:     "email@test.com",
		AccessRestricted: false,
		Type:             "distance",
	}

	t.Log("A registration account can't add an event, or be made the owner of one.")
	assert.Equal(t, http.StatusUnauthorized, sendAs(t, h.RAddEvent, registration, types.AddEventRequest{Event: newEvent}).Code)
	assert.Equal(t, http.StatusUnauthorized, sendAs(t, h.RAddEvent, registration, types.AddEventRequest{Email: &registration.Email, Event: newEvent}).Code)
	assert.Equal(t, http.StatusBadRequest, sendAs(t, h.RAddEvent, admin, types.AddEventRequest{Email: &registration.Email, Event: newEvent}).Code)
	added, err := database.GetEvent("regevent")
	assert.NoError(t, err)
	assert.Nil(t, added)

	t.Log("It can't change an event, even one it owns from before it was a registration account.")
	owned, err := database.AddEvent(types.Event{
		AccountIdentifier: registration.Identifier,
		Name:              "Owned Event",
		CertificateName:   "An Event",
		Slug:              "ownedevent",
		ContactEmail:      "email@test.com",
		Type:              "distance",
	})
	if !assert.NoError(t, err) || !assert.NotNil(t, owned) {
		t.FailNow()
	}
	year := types.RequestYear{
		Year:        "2022",
		DateTime:    "2022/04/06 09:00:00 -07:00",
		DaysAllowed: 1,
		RankingType: "chip",
	}
	_, err = database.AddEventYear(types.EventYear{
		EventIdentifier: owned.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 4, 6, 9, 0, 0, 0, time.UTC),
		DaysAllowed:     1,
		RankingType:     "chip",
	})
	assert.NoError(t, err)
	update := *owned
	update.Name = "Renamed Event"
	assert.Equal(t, http.StatusUnauthorized, sendAs(t, h.RUpdateEvent, registration, types.UpdateEventRequest{Event: update}).Code)
	assert.Equal(t, http.StatusUnauthorized, sendAs(t, h.RAddEventYear, registration, types.ModifyEventYearRequest{Slug: owned.Slug, EventYear: year}).Code)
	year.Year = "2021"
	assert.Equal(t, http.StatusUnauthorized, sendAs(t, h.RUpdateEventYear, registration, types.ModifyEventYearRequest{Slug: owned.Slug, EventYear: year}).Code)
	assert.Equal(t, http.StatusUnauthorized, sendAs(t, h.RDeleteEventYear, registration, types.DeleteEventYearRequest{Slug: owned.Slug, Year: "2021"}).Code)
	assert.Equal(t, http.StatusUnauthorized, sendAs(t, h.RDeleteEvent, registration, types.DeleteEventRequest{Slug: owned.Slug}).Code)
	still, err := database.GetEvent(owned.Slug)
	if assert.NoError(t, err) && assert.NotNil(t, still) {
		assert.Equal(t, "Owned Event", still.Name)
	}
	years, err := database.GetEventYears(owned.Slug)
	if assert.NoError(t, err) {
		assert.Len(t, years, 1)
	}

	t.Log("It can still see the events and years it works with.")
	assert.Equal(t, http.StatusOK, sendAs(t, h.RGetEvents, registration, types.GetREventsRequest{}).Code)
}
