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

func TestGetResults(t *testing.T) {
	// POST, /results
	variables, finalize := setupTests(t)
	defer finalize(t)
	e := echo.New()
	h := Handler{}
	// Test no key
	t.Log("Testing no key given.")
	body, err := json.Marshal(types.GetResultsRequest{
		Slug: variables.events["event1"].Slug,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/results", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response := httptest.NewRecorder()
	c := e.NewContext(request, response)
	if assert.NoError(t, h.GetResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test expired key
	t.Log("Testing expired key.")
	request = httptest.NewRequest(http.MethodPost, "/results", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["expired"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid key
	t.Log("Testing invalid key.")
	request = httptest.NewRequest(http.MethodPost, "/results", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer not-a-valid-key")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid authorization header
	t.Log("Testing invalid authorization header.")
	request = httptest.NewRequest(http.MethodPost, "/results", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "not-a-valid-auth-header")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test bad request
	t.Log("Testing bad request.")
	request = httptest.NewRequest(http.MethodPost, "/results", strings.NewReader("////"))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetResults(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test no slug
	t.Log("Testing no slug.")
	request = httptest.NewRequest(http.MethodPost, "/results", strings.NewReader("{}"))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetResults(c)) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
	// Test wrong content type
	t.Log("Testing wrong content type.")
	request = httptest.NewRequest(http.MethodPost, "/results", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMETextHTML)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetResults(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test invalid host
	t.Log("Testing invalid host.")
	request = httptest.NewRequest(http.MethodPost, "/results", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test a valid request with just a slug.
	t.Log("Testing slug only.")
	request = httptest.NewRequest(http.MethodPost, "/results", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 500, resp.Count)
			// number of distances
			assert.Equal(t, 2, len(resp.Results))
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
			assert.Equal(t, variables.events["event1"].Slug, resp.Event.Slug)
			assert.Equal(t, variables.events["event1"].Website, resp.Event.Website)
			assert.Equal(t, variables.events["event1"].Image, resp.Event.Image)
			assert.Equal(t, variables.events["event1"].ContactEmail, resp.Event.ContactEmail)
			assert.Equal(t, variables.events["event1"].AccessRestricted, resp.Event.AccessRestricted)
			assert.Equal(t, variables.events["event1"].Type, resp.Event.Type)
			assert.Equal(t, variables.events["event1"].RecentTime, resp.Event.RecentTime)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			assert.Equal(t, variables.eventYears["event1"]["2021"].Year, resp.EventYear.Year)
			assert.Equal(t, variables.eventYears["event1"]["2021"].DateTime.Local(), resp.EventYear.DateTime)
			assert.Equal(t, 2, len(resp.Years))
			// ResultParticipants
			assert.Equal(t, 500, len(resp.Participants))
			// Distances
			assert.Equal(t, len(variables.distances["event1"]["2021"]), len(resp.Distances))
		}
	}
	// Test with slug, limits
	t.Log("Testing slug with limits/page.")
	var limit = 51
	var page = 1
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:  variables.events["event1"].Slug,
		Limit: &limit,
		Page:  &page,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	var testCorrect types.Result
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 51, resp.Count)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			testCorrect = resp.Results["Marathon"][50]
			// ResultParticipants
			assert.Equal(t, 500, len(resp.Participants))
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
			// Distances
			assert.Equal(t, len(variables.distances["event1"]["2021"]), len(resp.Distances))
		}
	}
	// verify pages work properly
	t.Log("Testing slug with limits/page - verifying second page returns next values.")
	limit = 50
	page = 2
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:  variables.events["event1"].Slug,
		Limit: &limit,
		Page:  &page,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			assert.Equal(t, 50, resp.Count)
			assert.Equal(t, testCorrect, resp.Results["Marathon"][0])
			// ResultParticipants
			assert.Equal(t, 500, len(resp.Participants))
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
			// Distances
			assert.Equal(t, len(variables.distances["event1"]["2021"]), len(resp.Distances))
		}
	}
	// Test with slug, distance
	t.Log("Testing with slug and distance defined.")
	distance := "Marathon"
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:     variables.events["event1"].Slug,
		Distance: &distance,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 300, resp.Count)
			// number of distances
			assert.Equal(t, 1, len(resp.Results))
			assert.Equal(t, variables.events["event1"].Slug, resp.Event.Slug)
			assert.Equal(t, variables.events["event1"].Website, resp.Event.Website)
			assert.Equal(t, variables.events["event1"].Image, resp.Event.Image)
			assert.Equal(t, variables.events["event1"].ContactEmail, resp.Event.ContactEmail)
			assert.Equal(t, variables.events["event1"].AccessRestricted, resp.Event.AccessRestricted)
			assert.Equal(t, variables.events["event1"].Type, resp.Event.Type)
			assert.Equal(t, variables.events["event1"].RecentTime, resp.Event.RecentTime)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			assert.Equal(t, variables.eventYears["event1"]["2021"].Year, resp.EventYear.Year)
			assert.Equal(t, variables.eventYears["event1"]["2021"].DateTime.Local(), resp.EventYear.DateTime)
			assert.Equal(t, 2, len(resp.Years))
			// ResultParticipants
			assert.Equal(t, 500, len(resp.Participants))
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
			// Distances
			assert.Equal(t, len(variables.distances["event1"]["2021"]), len(resp.Distances))
		}
	}
	// Test with slug, distance, limits
	t.Log("Testing with slug and distance defined as well as limit/page.")
	limit = 51
	page = 1
	distance = "2 Mile"
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:     variables.events["event1"].Slug,
		Limit:    &limit,
		Page:     &page,
		Distance: &distance,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 51, resp.Count)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			testCorrect = resp.Results["2 Mile"][50]
			// ResultParticipants
			assert.Equal(t, 500, len(resp.Participants))
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
			// Distances
			assert.Equal(t, len(variables.distances["event1"]["2021"]), len(resp.Distances))
		}
	}
	// verify pages work properly
	t.Log("Testing with slug and distance defined as well as limit/page - verifying page correctness.")
	limit = 50
	page = 2
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:     variables.events["event1"].Slug,
		Limit:    &limit,
		Page:     &page,
		Distance: &distance,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 50, resp.Count)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			assert.Equal(t, testCorrect, resp.Results["2 Mile"][0])
			// ResultParticipants
			assert.Equal(t, 500, len(resp.Participants))
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
			// Distances
			assert.Equal(t, len(variables.distances["event1"]["2021"]), len(resp.Distances))
		}
	}
	// Test with slug and year
	t.Log("Testing with slug and year.")
	year := variables.eventYears["event1"]["2020"].Year
	body, err = json.Marshal(types.GetResultsRequest{
		Slug: variables.events["event1"].Slug,
		Year: &year,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 4, resp.Count)
			// number of distances
			assert.Equal(t, 2, len(resp.Results))
			assert.Equal(t, variables.events["event1"].Slug, resp.Event.Slug)
			assert.Equal(t, variables.events["event1"].Website, resp.Event.Website)
			assert.Equal(t, variables.events["event1"].Image, resp.Event.Image)
			assert.Equal(t, variables.events["event1"].ContactEmail, resp.Event.ContactEmail)
			assert.Equal(t, variables.events["event1"].AccessRestricted, resp.Event.AccessRestricted)
			assert.Equal(t, variables.events["event1"].Type, resp.Event.Type)
			assert.Equal(t, variables.events["event1"].RecentTime, resp.Event.RecentTime)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			assert.Equal(t, variables.eventYears["event1"]["2020"].Year, resp.EventYear.Year)
			assert.Equal(t, variables.eventYears["event1"]["2020"].DateTime.Local(), resp.EventYear.DateTime)
			assert.Equal(t, 2, len(resp.Years))
			// ResultParticipants
			assert.Equal(t, 4, len(resp.Participants))
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2020"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
			// Distances
			assert.Equal(t, len(variables.distances["event1"]["2020"]), len(resp.Distances))
		}
	}
	// Test with slug, year and limits
	t.Log("Testing with slug and year as well as limit/page.")
	limit = 51
	page = 1
	year = "2021"
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:  variables.events["event1"].Slug,
		Limit: &limit,
		Page:  &page,
		Year:  &year,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 51, resp.Count)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			testCorrect = resp.Results["Marathon"][50]
			// ResultParticipants
			assert.Equal(t, 500, len(resp.Participants))
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
			// Distances
			assert.Equal(t, len(variables.distances["event1"]["2021"]), len(resp.Distances))
		}
	}
	// verify pages work properly
	t.Log("Testing with slug and year as well as limit/page - verifying page correctness.")
	limit = 50
	page = 2
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:  variables.events["event1"].Slug,
		Limit: &limit,
		Page:  &page,
		Year:  &year,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 50, resp.Count)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			assert.Equal(t, testCorrect, resp.Results["Marathon"][0])
			// ResultParticipants
			assert.Equal(t, 500, len(resp.Participants))
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
			// Distances
			assert.Equal(t, len(variables.distances["event1"]["2021"]), len(resp.Distances))
		}
	}
	// Test with slug, year, distance
	t.Log("Testing with slug, year, and distance.")
	distance = "2 Mile"
	year = "2020"
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:     variables.events["event1"].Slug,
		Year:     &year,
		Distance: &distance,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 1, resp.Count)
			// number of distances
			assert.Equal(t, 1, len(resp.Results))
			assert.Equal(t, variables.events["event1"].Slug, resp.Event.Slug)
			assert.Equal(t, variables.events["event1"].Website, resp.Event.Website)
			assert.Equal(t, variables.events["event1"].Image, resp.Event.Image)
			assert.Equal(t, variables.events["event1"].ContactEmail, resp.Event.ContactEmail)
			assert.Equal(t, variables.events["event1"].AccessRestricted, resp.Event.AccessRestricted)
			assert.Equal(t, variables.events["event1"].Type, resp.Event.Type)
			assert.Equal(t, variables.events["event1"].RecentTime, resp.Event.RecentTime)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			assert.Equal(t, variables.eventYears["event1"]["2020"].Year, resp.EventYear.Year)
			assert.Equal(t, variables.eventYears["event1"]["2020"].DateTime.Local(), resp.EventYear.DateTime)
			assert.Equal(t, 2, len(resp.Years))
			// ResultParticipants
			assert.Equal(t, 4, len(resp.Participants))
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2020"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
			// Distances
			assert.Equal(t, len(variables.distances["event1"]["2020"]), len(resp.Distances))
		}
	}
	// Test with slug, year, distance, limits
	t.Log("Testing with slug, year, and distance as well as limit/page.")
	limit = 51
	page = 1
	distance = "2 Mile"
	year = "2021"
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:     variables.events["event1"].Slug,
		Limit:    &limit,
		Page:     &page,
		Year:     &year,
		Distance: &distance,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 51, resp.Count)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			testCorrect = resp.Results["2 Mile"][50]
			// ResultParticipants
			assert.Equal(t, 500, len(resp.Participants))
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
			// Distances
			assert.Equal(t, len(variables.distances["event1"]["2021"]), len(resp.Distances))
		}
	}
	// verify pages work properly
	t.Log("Testing with slug, year, and distance as well as limit/page - verifying page correctness.")
	limit = 50
	page = 2
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:     variables.events["event1"].Slug,
		Limit:    &limit,
		Page:     &page,
		Year:     &year,
		Distance: &distance,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 50, resp.Count)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			assert.Equal(t, testCorrect, resp.Results["2 Mile"][0])
			// ResultParticipants
			assert.Equal(t, 500, len(resp.Participants))
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
			// Distances
			assert.Equal(t, len(variables.distances["event1"]["2021"]), len(resp.Distances))
		}
	}
	// Test invalid event
	t.Log("Testing event not found.")
	body, err = json.Marshal(types.GetResultsRequest{
		Slug: "invalid event",
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetResults(c)) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
	// Test valid event deleted year
	year = "2025"
	body, err = json.Marshal(types.GetResultsRequest{
		Slug: "event2",
		Year: &year,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetResults(c)) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
	// Test valid event invalid year
	year = "2000"
	body, err = json.Marshal(types.GetResultsRequest{
		Slug: "event2",
		Year: &year,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetResults(c)) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
	// Test valid event, valid year, invalid distance
	year = "2021"
	distance = "invalid-distance"
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:     "event2",
		Year:     &year,
		Distance: &distance,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 0, resp.Count)
			event := variables.events["event2"]
			assert.True(t, event.Equals(&resp.Event))
			assert.Equal(t, 0, len(resp.Results))
			// ResultParticipants
			assert.Equal(t, 4, len(resp.Participants))
			// Distances
			assert.Nil(t, resp.Distances)
		}
	}
	// Test valid key with restricted event (not authorized)
	t.Log("Testing restricted event but unauthorized key (not authorized).")
	body, err = json.Marshal(types.GetResultsRequest{
		Slug: variables.events["event2"].Slug,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["write"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test valid key with restricted event (authorized)
	t.Log("Testing restricted event but unauthorized key (authorized).")
	body, err = json.Marshal(types.GetResultsRequest{
		Slug: variables.events["event2"].Slug,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete2"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 4, resp.Count)
			// number of distances
			assert.Equal(t, 2, len(resp.Results))
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event2"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
			assert.Equal(t, variables.events["event2"].Slug, resp.Event.Slug)
			assert.Equal(t, variables.events["event2"].Website, resp.Event.Website)
			assert.Equal(t, variables.events["event2"].Image, resp.Event.Image)
			assert.Equal(t, variables.events["event2"].ContactEmail, resp.Event.ContactEmail)
			assert.Equal(t, variables.events["event2"].AccessRestricted, resp.Event.AccessRestricted)
			assert.Equal(t, variables.events["event2"].Type, resp.Event.Type)
			assert.Equal(t, variables.events["event2"].RecentTime, resp.Event.RecentTime)
			event := variables.events["event2"]
			assert.True(t, event.Equals(&resp.Event))
			assert.Equal(t, variables.eventYears["event2"]["2021"].Year, resp.EventYear.Year)
			assert.Equal(t, variables.eventYears["event2"]["2021"].DateTime.Local(), resp.EventYear.DateTime)
			assert.Equal(t, 3, len(resp.Years))
			// ResultParticipants
			assert.Equal(t, 4, len(resp.Participants))
			// Distances
			assert.Equal(t, len(variables.distances["event2"]["2021"]), len(resp.Distances))
		}
	}
}

func TestGetAllResults(t *testing.T) {
	// POST, /results/all
	variables, finalize := setupTests(t)
	defer finalize(t)
	e := echo.New()
	h := Handler{}
	// Test no key
	t.Log("Testing no key given.")
	body, err := json.Marshal(types.GetResultsRequest{
		Slug: variables.events["event1"].Slug,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/results/all", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response := httptest.NewRecorder()
	c := e.NewContext(request, response)
	if assert.NoError(t, h.GetAllResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test expired key
	t.Log("Testing expired key.")
	request = httptest.NewRequest(http.MethodPost, "/results/all", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["expired"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetAllResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid key
	t.Log("Testing invalid key.")
	request = httptest.NewRequest(http.MethodPost, "/results/all", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer not-a-valid-key")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetAllResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid authorization header
	t.Log("Testing invalid authorization header.")
	request = httptest.NewRequest(http.MethodPost, "/results/all", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "not-a-valid-auth-header")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetAllResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test bad request
	t.Log("Testing bad request.")
	request = httptest.NewRequest(http.MethodPost, "/results/all", strings.NewReader("////"))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetAllResults(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test no slug
	t.Log("Testing no slug.")
	request = httptest.NewRequest(http.MethodPost, "/results/all", strings.NewReader("{}"))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetAllResults(c)) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
	// Test wrong content type
	t.Log("Testing wrong content type.")
	request = httptest.NewRequest(http.MethodPost, "/results/all", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMETextHTML)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetAllResults(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test invalid host
	t.Log("Testing invalid host.")
	request = httptest.NewRequest(http.MethodPost, "/results/all", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetAllResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test a valid request with just a slug.
	t.Log("Testing slug only.")
	request = httptest.NewRequest(http.MethodPost, "/results/all", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetAllResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 800, resp.Count)
			// number of distances
			assert.Equal(t, 2, len(resp.Results))
			assert.Equal(t, variables.events["event1"].Slug, resp.Event.Slug)
			assert.Equal(t, variables.events["event1"].Website, resp.Event.Website)
			assert.Equal(t, variables.events["event1"].Image, resp.Event.Image)
			assert.Equal(t, variables.events["event1"].ContactEmail, resp.Event.ContactEmail)
			assert.Equal(t, variables.events["event1"].AccessRestricted, resp.Event.AccessRestricted)
			assert.Equal(t, variables.events["event1"].Type, resp.Event.Type)
			assert.Equal(t, variables.events["event1"].RecentTime, resp.Event.RecentTime)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			assert.Equal(t, variables.eventYears["event1"]["2021"].Year, resp.EventYear.Year)
			assert.Equal(t, variables.eventYears["event1"]["2021"].DateTime.Local(), resp.EventYear.DateTime)
			assert.Equal(t, 2, len(resp.Years))
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
		}
	}
	// Test with slug, limits
	t.Log("Testing slug with limits/page.")
	var limit = 51
	var page = 1
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:  variables.events["event1"].Slug,
		Limit: &limit,
		Page:  &page,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/all", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	var testCorrect types.Result
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetAllResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 51, resp.Count)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			testCorrect = resp.Results["Marathon"][50]
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
		}
	}
	// verify pages work properly
	t.Log("Testing slug with limits/page - verifying second page returns next values.")
	limit = 50
	page = 2
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:  variables.events["event1"].Slug,
		Limit: &limit,
		Page:  &page,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/all", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetAllResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 50, resp.Count)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			assert.Equal(t, testCorrect, resp.Results["Marathon"][0])
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
		}
	}
	// Test with slug, distance
	t.Log("Testing with slug and distance defined.")
	distance := "Marathon"
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:     variables.events["event1"].Slug,
		Distance: &distance,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/all", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetAllResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 600, resp.Count)
			// number of distances
			assert.Equal(t, 1, len(resp.Results))
			assert.Equal(t, variables.events["event1"].Slug, resp.Event.Slug)
			assert.Equal(t, variables.events["event1"].Website, resp.Event.Website)
			assert.Equal(t, variables.events["event1"].Image, resp.Event.Image)
			assert.Equal(t, variables.events["event1"].ContactEmail, resp.Event.ContactEmail)
			assert.Equal(t, variables.events["event1"].AccessRestricted, resp.Event.AccessRestricted)
			assert.Equal(t, variables.events["event1"].Type, resp.Event.Type)
			assert.Equal(t, variables.events["event1"].RecentTime, resp.Event.RecentTime)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			assert.Equal(t, variables.eventYears["event1"]["2021"].Year, resp.EventYear.Year)
			assert.Equal(t, variables.eventYears["event1"]["2021"].DateTime.Local(), resp.EventYear.DateTime)
			assert.Equal(t, 2, len(resp.Years))
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
		}
	}
	// Test with slug, distance, limits
	t.Log("Testing with slug and distance defined as well as limit/page.")
	limit = 51
	page = 1
	distance = "2 Mile"
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:     variables.events["event1"].Slug,
		Limit:    &limit,
		Page:     &page,
		Distance: &distance,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/all", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetAllResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 51, resp.Count)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			testCorrect = resp.Results["2 Mile"][50]
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
		}
	}
	// verify pages work properly
	t.Log("Testing with slug and distance defined as well as limit/page - verifying page correctness.")
	limit = 50
	page = 2
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:     variables.events["event1"].Slug,
		Limit:    &limit,
		Page:     &page,
		Distance: &distance,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/all", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetAllResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 50, resp.Count)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			assert.Equal(t, testCorrect, resp.Results["2 Mile"][0])
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
		}
	}
	// Test with slug and year
	t.Log("Testing with slug and year.")
	year := variables.eventYears["event1"]["2020"].Year
	body, err = json.Marshal(types.GetResultsRequest{
		Slug: variables.events["event1"].Slug,
		Year: &year,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/all", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetAllResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 5, resp.Count)
			// number of distances
			assert.Equal(t, 2, len(resp.Results))
			assert.Equal(t, variables.events["event1"].Slug, resp.Event.Slug)
			assert.Equal(t, variables.events["event1"].Website, resp.Event.Website)
			assert.Equal(t, variables.events["event1"].Image, resp.Event.Image)
			assert.Equal(t, variables.events["event1"].ContactEmail, resp.Event.ContactEmail)
			assert.Equal(t, variables.events["event1"].AccessRestricted, resp.Event.AccessRestricted)
			assert.Equal(t, variables.events["event1"].Type, resp.Event.Type)
			assert.Equal(t, variables.events["event1"].RecentTime, resp.Event.RecentTime)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			assert.Equal(t, variables.eventYears["event1"]["2020"].Year, resp.EventYear.Year)
			assert.Equal(t, variables.eventYears["event1"]["2020"].DateTime.Local(), resp.EventYear.DateTime)
			assert.Equal(t, 2, len(resp.Years))
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2020"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
		}
	}
	// Test with slug, year and limits
	t.Log("Testing with slug and year as well as limit/page.")
	limit = 51
	page = 1
	year = "2021"
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:  variables.events["event1"].Slug,
		Limit: &limit,
		Page:  &page,
		Year:  &year,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/all", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetAllResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 51, resp.Count)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			testCorrect = resp.Results["Marathon"][50]
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
		}
	}
	// verify pages work properly
	t.Log("Testing with slug and year as well as limit/page - verifying page correctness.")
	limit = 50
	page = 2
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:  variables.events["event1"].Slug,
		Limit: &limit,
		Page:  &page,
		Year:  &year,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/all", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetAllResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 50, resp.Count)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			assert.Equal(t, testCorrect, resp.Results["Marathon"][0])
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
		}
	}
	// Test with slug, year, distance
	t.Log("Testing with slug, year, and distance.")
	distance = "2 Mile"
	year = "2020"
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:     variables.events["event1"].Slug,
		Year:     &year,
		Distance: &distance,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/all", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetAllResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 2, resp.Count)
			// number of distances
			assert.Equal(t, 1, len(resp.Results))
			assert.Equal(t, variables.events["event1"].Slug, resp.Event.Slug)
			assert.Equal(t, variables.events["event1"].Website, resp.Event.Website)
			assert.Equal(t, variables.events["event1"].Image, resp.Event.Image)
			assert.Equal(t, variables.events["event1"].ContactEmail, resp.Event.ContactEmail)
			assert.Equal(t, variables.events["event1"].AccessRestricted, resp.Event.AccessRestricted)
			assert.Equal(t, variables.events["event1"].Type, resp.Event.Type)
			assert.Equal(t, variables.events["event1"].RecentTime, resp.Event.RecentTime)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			assert.Equal(t, variables.eventYears["event1"]["2020"].Year, resp.EventYear.Year)
			assert.Equal(t, variables.eventYears["event1"]["2020"].DateTime.Local(), resp.EventYear.DateTime)
			assert.Equal(t, 2, len(resp.Years))
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2020"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
		}
	}
	// Test with slug, year, distance, limits
	t.Log("Testing with slug, year, and distance as well as limit/page.")
	limit = 51
	page = 1
	distance = "2 Mile"
	year = "2021"
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:     variables.events["event1"].Slug,
		Limit:    &limit,
		Page:     &page,
		Year:     &year,
		Distance: &distance,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/all", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetAllResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 51, resp.Count)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			testCorrect = resp.Results["2 Mile"][50]
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
		}
	}
	// verify pages work properly
	t.Log("Testing with slug, year, and distance as well as limit/page - verifying page correctness.")
	limit = 50
	page = 2
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:     variables.events["event1"].Slug,
		Limit:    &limit,
		Page:     &page,
		Year:     &year,
		Distance: &distance,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/all", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetAllResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 50, resp.Count)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			assert.Equal(t, testCorrect, resp.Results["2 Mile"][0])
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
		}
	}
	// Test invalid event
	t.Log("Testing event not found.")
	body, err = json.Marshal(types.GetResultsRequest{
		Slug: "invalid event",
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/all", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetAllResults(c)) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
	// Test valid event invalid year
	year = "2000"
	body, err = json.Marshal(types.GetResultsRequest{
		Slug: "event1",
		Year: &year,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/all", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetAllResults(c)) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
	// Test valid event, valid year, invalid distance
	year = "2021"
	distance = "invalid-distance"
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:     "event2",
		Year:     &year,
		Distance: &distance,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/all", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetAllResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 0, resp.Count)
			assert.Equal(t, 0, len(resp.Results))
			event := variables.events["event2"]
			assert.True(t, event.Equals(&resp.Event))
		}
	}
	// Test valid key with restricted event
	t.Log("Testing restricted event but unauthorized key.")
	body, err = json.Marshal(types.GetResultsRequest{
		Slug: variables.events["event2"].Slug,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/all", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["write"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetAllResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
}

func TestGetFinishResults(t *testing.T) {
	// POST, /results/finish
	variables, finalize := setupTests(t)
	defer finalize(t)
	e := echo.New()
	h := Handler{}
	// Test no key
	t.Log("Testing no key given.")
	body, err := json.Marshal(types.GetResultsRequest{
		Slug: variables.events["event1"].Slug,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/results/finish", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response := httptest.NewRecorder()
	c := e.NewContext(request, response)
	if assert.NoError(t, h.GetFinishResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test expired key
	t.Log("Testing expired key.")
	request = httptest.NewRequest(http.MethodPost, "/results/finish", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["expired"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetFinishResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid key
	t.Log("Testing invalid key.")
	request = httptest.NewRequest(http.MethodPost, "/results/finish", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer not-a-valid-key")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetFinishResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid authorization header
	t.Log("Testing invalid authorization header.")
	request = httptest.NewRequest(http.MethodPost, "/results/finish", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "not-a-valid-auth-header")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetFinishResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test bad request
	t.Log("Testing bad request.")
	request = httptest.NewRequest(http.MethodPost, "/results/finish", strings.NewReader("////"))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetFinishResults(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test no slug
	t.Log("Testing no slug.")
	request = httptest.NewRequest(http.MethodPost, "/results/finish", strings.NewReader("{}"))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetFinishResults(c)) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
	// Test wrong content type
	t.Log("Testing wrong content type.")
	request = httptest.NewRequest(http.MethodPost, "/results/finish", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMETextHTML)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetFinishResults(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test invalid host
	t.Log("Testing invalid host.")
	request = httptest.NewRequest(http.MethodPost, "/results/finish", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetFinishResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test a valid request with just a slug.
	t.Log("Testing slug only.")
	request = httptest.NewRequest(http.MethodPost, "/results/finish", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetFinishResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 500, resp.Count)
			// number of distances
			assert.Equal(t, 2, len(resp.Results))
			assert.Equal(t, variables.events["event1"].Slug, resp.Event.Slug)
			assert.Equal(t, variables.events["event1"].Website, resp.Event.Website)
			assert.Equal(t, variables.events["event1"].Image, resp.Event.Image)
			assert.Equal(t, variables.events["event1"].ContactEmail, resp.Event.ContactEmail)
			assert.Equal(t, variables.events["event1"].AccessRestricted, resp.Event.AccessRestricted)
			assert.Equal(t, variables.events["event1"].Type, resp.Event.Type)
			assert.Equal(t, variables.events["event1"].RecentTime, resp.Event.RecentTime)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			assert.Equal(t, variables.eventYears["event1"]["2021"].Year, resp.EventYear.Year)
			assert.Equal(t, variables.eventYears["event1"]["2021"].DateTime.Local(), resp.EventYear.DateTime)
			assert.Equal(t, 2, len(resp.Years))
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
		}
	}
	// Test with slug, limits
	t.Log("Testing slug with limits/page.")
	var limit = 51
	var page = 1
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:  variables.events["event1"].Slug,
		Limit: &limit,
		Page:  &page,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/finish", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	var testCorrect types.Result
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetFinishResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 51, resp.Count)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			testCorrect = resp.Results["Marathon"][50]
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
		}
	}
	// verify pages work properly
	t.Log("Testing slug with limits/page - verifying second page returns next values.")
	limit = 50
	page = 2
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:  variables.events["event1"].Slug,
		Limit: &limit,
		Page:  &page,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/finish", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetFinishResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 50, resp.Count)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			assert.Equal(t, testCorrect, resp.Results["Marathon"][0])
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
		}
	}
	// Test with slug, distance
	t.Log("Testing with slug and distance defined.")
	distance := "Marathon"
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:     variables.events["event1"].Slug,
		Distance: &distance,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/finish", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetFinishResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 300, resp.Count)
			// number of distances
			assert.Equal(t, 1, len(resp.Results))
			assert.Equal(t, variables.events["event1"].Slug, resp.Event.Slug)
			assert.Equal(t, variables.events["event1"].Website, resp.Event.Website)
			assert.Equal(t, variables.events["event1"].Image, resp.Event.Image)
			assert.Equal(t, variables.events["event1"].ContactEmail, resp.Event.ContactEmail)
			assert.Equal(t, variables.events["event1"].AccessRestricted, resp.Event.AccessRestricted)
			assert.Equal(t, variables.events["event1"].Type, resp.Event.Type)
			assert.Equal(t, variables.events["event1"].RecentTime, resp.Event.RecentTime)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			assert.Equal(t, variables.eventYears["event1"]["2021"].Year, resp.EventYear.Year)
			assert.Equal(t, variables.eventYears["event1"]["2021"].DateTime.Local(), resp.EventYear.DateTime)
			assert.Equal(t, 2, len(resp.Years))
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
		}
	}
	// Test with slug, distance, limits
	t.Log("Testing with slug and distance defined as well as limit/page.")
	limit = 51
	page = 1
	distance = "2 Mile"
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:     variables.events["event1"].Slug,
		Limit:    &limit,
		Page:     &page,
		Distance: &distance,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/finish", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetFinishResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 51, resp.Count)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			testCorrect = resp.Results["2 Mile"][50]
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
		}
	}
	// verify pages work properly
	t.Log("Testing with slug and distance defined as well as limit/page - verifying page correctness.")
	limit = 50
	page = 2
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:     variables.events["event1"].Slug,
		Limit:    &limit,
		Page:     &page,
		Distance: &distance,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/finish", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetFinishResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 50, resp.Count)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			assert.Equal(t, testCorrect, resp.Results["2 Mile"][0])
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
		}
	}
	// Test with slug and year
	t.Log("Testing with slug and year.")
	year := variables.eventYears["event1"]["2020"].Year
	body, err = json.Marshal(types.GetResultsRequest{
		Slug: variables.events["event1"].Slug,
		Year: &year,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/finish", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetFinishResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 4, resp.Count)
			// number of distances
			assert.Equal(t, 2, len(resp.Results))
			assert.Equal(t, variables.events["event1"].Slug, resp.Event.Slug)
			assert.Equal(t, variables.events["event1"].Website, resp.Event.Website)
			assert.Equal(t, variables.events["event1"].Image, resp.Event.Image)
			assert.Equal(t, variables.events["event1"].ContactEmail, resp.Event.ContactEmail)
			assert.Equal(t, variables.events["event1"].AccessRestricted, resp.Event.AccessRestricted)
			assert.Equal(t, variables.events["event1"].Type, resp.Event.Type)
			assert.Equal(t, variables.events["event1"].RecentTime, resp.Event.RecentTime)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			assert.Equal(t, variables.eventYears["event1"]["2020"].Year, resp.EventYear.Year)
			assert.Equal(t, variables.eventYears["event1"]["2020"].DateTime.Local(), resp.EventYear.DateTime)
			assert.Equal(t, 2, len(resp.Years))
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2020"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
		}
	}
	// Test with slug, year and limits
	t.Log("Testing with slug and year as well as limit/page.")
	limit = 51
	page = 1
	year = "2021"
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:  variables.events["event1"].Slug,
		Limit: &limit,
		Page:  &page,
		Year:  &year,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/finish", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetFinishResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 51, resp.Count)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			testCorrect = resp.Results["Marathon"][50]
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
		}
	}
	// verify pages work properly
	t.Log("Testing with slug and year as well as limit/page - verifying page correctness.")
	limit = 50
	page = 2
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:  variables.events["event1"].Slug,
		Limit: &limit,
		Page:  &page,
		Year:  &year,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/finish", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetFinishResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 50, resp.Count)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			assert.Equal(t, testCorrect, resp.Results["Marathon"][0])
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
		}
	}
	// Test with slug, year, distance
	t.Log("Testing with slug, year, and distance.")
	distance = "2 Mile"
	year = "2020"
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:     variables.events["event1"].Slug,
		Year:     &year,
		Distance: &distance,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/finish", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetFinishResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 1, resp.Count)
			// number of distances
			assert.Equal(t, 1, len(resp.Results))
			assert.Equal(t, variables.events["event1"].Slug, resp.Event.Slug)
			assert.Equal(t, variables.events["event1"].Website, resp.Event.Website)
			assert.Equal(t, variables.events["event1"].Image, resp.Event.Image)
			assert.Equal(t, variables.events["event1"].ContactEmail, resp.Event.ContactEmail)
			assert.Equal(t, variables.events["event1"].AccessRestricted, resp.Event.AccessRestricted)
			assert.Equal(t, variables.events["event1"].Type, resp.Event.Type)
			assert.Equal(t, variables.events["event1"].RecentTime, resp.Event.RecentTime)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			assert.Equal(t, variables.eventYears["event1"]["2020"].Year, resp.EventYear.Year)
			assert.Equal(t, variables.eventYears["event1"]["2020"].DateTime.Local(), resp.EventYear.DateTime)
			assert.Equal(t, 2, len(resp.Years))
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2020"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
		}
	}
	// Test with slug, year, distance, limits
	t.Log("Testing with slug, year, and distance as well as limit/page.")
	limit = 51
	page = 1
	distance = "2 Mile"
	year = "2021"
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:     variables.events["event1"].Slug,
		Limit:    &limit,
		Page:     &page,
		Year:     &year,
		Distance: &distance,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/finish", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetFinishResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 51, resp.Count)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			testCorrect = resp.Results["2 Mile"][50]
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
		}
	}
	// verify pages work properly
	t.Log("Testing with slug, year, and distance as well as limit/page - verifying page correctness.")
	limit = 50
	page = 2
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:     variables.events["event1"].Slug,
		Limit:    &limit,
		Page:     &page,
		Year:     &year,
		Distance: &distance,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/finish", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetFinishResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 50, resp.Count)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			assert.Equal(t, testCorrect, resp.Results["2 Mile"][0])
			// verify the actual results returned
			for _, res := range resp.Results {
				for _, outer := range res {
					found := false
					for _, inner := range variables.results["event1"]["2021"] {
						if inner.Equals(&outer) {
							found = true
							break
						}
					}
					assert.True(t, found)
				}
			}
		}
	}
	// Test invalid event
	t.Log("Testing event not found.")
	body, err = json.Marshal(types.GetResultsRequest{
		Slug: "invalid event",
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/finish", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetFinishResults(c)) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
	// Test valid event invalid year
	year = "2000"
	body, err = json.Marshal(types.GetResultsRequest{
		Slug: "event2",
		Year: &year,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/finish", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetFinishResults(c)) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
	// Test valid event, valid year, invalid distance
	year = "2021"
	distance = "invalid-distance"
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:     "event2",
		Year:     &year,
		Distance: &distance,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/finish", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetFinishResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 0, resp.Count)
			assert.Equal(t, 0, len(resp.Results))
			event := variables.events["event2"]
			assert.True(t, event.Equals(&resp.Event))
		}
	}
	// Test valid key with restricted event
	t.Log("Testing restricted event but unauthorized key.")
	body, err = json.Marshal(types.GetResultsRequest{
		Slug: variables.events["event2"].Slug,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/finish", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["write"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetFinishResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
}

func TestGetBibResults(t *testing.T) {
	// POST, /results/bib
	variables, finalize := setupTests(t)
	defer finalize(t)
	e := echo.New()
	h := Handler{}
	// Test no key
	t.Log("Testing no key given.")
	body, err := json.Marshal(types.GetBibResultsRequest{
		Slug: variables.events["event1"].Slug,
		Year: variables.eventYears["event1"]["2021"].Year,
		Bib:  "0",
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/results/bib", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response := httptest.NewRecorder()
	c := e.NewContext(request, response)
	if assert.NoError(t, h.GetBibResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test expired key
	t.Log("Testing expired key.")
	request = httptest.NewRequest(http.MethodPost, "/results/bib", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["expired"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetBibResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid key
	t.Log("Testing invalid key.")
	request = httptest.NewRequest(http.MethodPost, "/results/bib", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer not-a-valid-key")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetBibResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid authorization header
	t.Log("Testing invalid authorization header.")
	request = httptest.NewRequest(http.MethodPost, "/results/bib", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "not-a-valid-auth-header")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetBibResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test bad request
	t.Log("Testing bad request.")
	request = httptest.NewRequest(http.MethodPost, "/results/bib", strings.NewReader("////"))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetBibResults(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test no slug
	t.Log("Testing no slug.")
	request = httptest.NewRequest(http.MethodPost, "/results/bib", strings.NewReader("{}"))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetBibResults(c)) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
	// Test wrong content type
	t.Log("Testing wrong content type.")
	request = httptest.NewRequest(http.MethodPost, "/results/bib", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMETextHTML)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetBibResults(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test invalid host
	t.Log("Testing invalid host.")
	request = httptest.NewRequest(http.MethodPost, "/results/bib", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetBibResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test a valid request
	t.Log("Testing valid request - segments.")
	request = httptest.NewRequest(http.MethodPost, "/results/bib", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetBibResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetBibResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 2, len(resp.Results))
			assert.Equal(t, variables.events["event1"].Slug, resp.Event.Slug)
			assert.Equal(t, variables.events["event1"].Website, resp.Event.Website)
			assert.Equal(t, variables.events["event1"].Image, resp.Event.Image)
			assert.Equal(t, variables.events["event1"].ContactEmail, resp.Event.ContactEmail)
			assert.Equal(t, variables.events["event1"].AccessRestricted, resp.Event.AccessRestricted)
			assert.Equal(t, variables.events["event1"].Type, resp.Event.Type)
			assert.Equal(t, variables.events["event1"].RecentTime, resp.Event.RecentTime)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			assert.Equal(t, variables.eventYears["event1"]["2021"].Year, resp.EventYear.Year)
			assert.Equal(t, variables.eventYears["event1"]["2021"].DateTime.Local(), resp.EventYear.DateTime)
			assert.NotNil(t, resp.Person)
			// verify the actual results returned
			for _, outer := range resp.Results {
				found := false
				for _, inner := range variables.results["event1"]["2021"] {
					if inner.Equals(&outer) {
						found = true
						break
					}
				}
				assert.True(t, found)
			}
			// segments
			assert.Equal(t, 3, len(resp.Segments))
			for _, outer := range resp.Segments {
				found := false
				for _, inner := range variables.segments["event1"]["2021"] {
					if outer.Equals(inner) {
						found = true
					}
				}
				assert.True(t, found)
			}
			assert.NotNil(t, resp.Distance)
			assert.Equal(t, variables.distances["event1"]["2021"][0].Name, resp.Distance.Name)
			assert.Equal(t, variables.distances["event1"]["2021"][0].Certification, resp.Distance.Certification)
		}
	}
	// Test a valid request
	t.Log("Testing valid request - no segments.")
	body, err = json.Marshal(types.GetBibResultsRequest{
		Slug: variables.events["event1"].Slug,
		Year: variables.eventYears["event1"]["2021"].Year,
		Bib:  "301",
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/bib", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetBibResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetBibResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 1, len(resp.Results))
			assert.Equal(t, variables.events["event1"].Slug, resp.Event.Slug)
			assert.Equal(t, variables.events["event1"].Website, resp.Event.Website)
			assert.Equal(t, variables.events["event1"].Image, resp.Event.Image)
			assert.Equal(t, variables.events["event1"].ContactEmail, resp.Event.ContactEmail)
			assert.Equal(t, variables.events["event1"].AccessRestricted, resp.Event.AccessRestricted)
			assert.Equal(t, variables.events["event1"].Type, resp.Event.Type)
			assert.Equal(t, variables.events["event1"].RecentTime, resp.Event.RecentTime)
			event := variables.events["event1"]
			assert.True(t, event.Equals(&resp.Event))
			assert.Equal(t, variables.eventYears["event1"]["2021"].Year, resp.EventYear.Year)
			assert.Equal(t, variables.eventYears["event1"]["2021"].DateTime.Local(), resp.EventYear.DateTime)
			assert.NotNil(t, resp.Person)
			// first result
			assert.Equal(t, variables.results["event1"]["2021"][601], resp.Results[0])
			// segments
			assert.Equal(t, 0, len(resp.Segments))
			// No distance uploaded for 2 Mile
			assert.Nil(t, resp.Distance)
			// verify the actual results returned
			for _, outer := range resp.Results {
				found := false
				for _, inner := range variables.results["event1"]["2021"] {
					if inner.Equals(&outer) {
						found = true
						break
					}
				}
				assert.True(t, found)
			}
		}
	}
	// Test invalid event
	t.Log("Testing invalid event, valid year/bib.")
	body, err = json.Marshal(types.GetBibResultsRequest{
		Slug: "invalid-event",
		Year: "2021",
		Bib:  "0",
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/bib", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetBibResults(c)) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
	// Test valid event, invalid year
	t.Log("Testing valid event/bib, invalid year.")
	body, err = json.Marshal(types.GetBibResultsRequest{
		Slug: variables.events["event1"].Slug,
		Year: "invalid-year",
		Bib:  "0",
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/bib", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetBibResults(c)) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
	// Test valid event invalid bib
	t.Log("Testing valid event/year, invalid bib.")
	body, err = json.Marshal(types.GetBibResultsRequest{
		Slug: variables.events["event1"].Slug,
		Year: variables.eventYears["event1"]["2021"].Year,
		Bib:  "invalid-bib",
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/bib", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetBibResults(c)) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
	// Test valid key with restricted event
	t.Log("Testing valid key with restricted event.")
	body, err = json.Marshal(types.GetBibResultsRequest{
		Slug: variables.events["event2"].Slug,
		Year: variables.eventYears["event1"]["2021"].Year,
		Bib:  "100",
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/bib", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["write"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetBibResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
}

func TestAddResults(t *testing.T) {
	// POST, /results/add
	variables, finalize := setupTests(t)
	defer finalize(t)
	e := echo.New()
	h := Handler{}
	h.Setup()
	// add eventYear to upload to
	eventYear, err := database.AddEventYear(types.EventYear{
		EventIdentifier: variables.events["event2"].Identifier,
		Year:            "2023",
		DateTime:        time.Date(2023, 04, 05, 11, 0, 0, 0, time.Local),
		DaysAllowed:     1,
		RankingType:     "chip",
	})
	assert.NoError(t, err)
	// Test no key
	results := variables.results["event2"]["2021"]
	t.Log("Testing no key given.")
	body, err := json.Marshal(types.AddResultsRequest{
		Slug:    variables.events["event2"].Slug,
		Year:    "2023",
		Results: results,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/results/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response := httptest.NewRecorder()
	c := e.NewContext(request, response)
	if assert.NoError(t, h.AddResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test expired key
	t.Log("Testing expired key.")
	request = httptest.NewRequest(http.MethodPost, "/results/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["expired"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid key
	t.Log("Testing invalid key.")
	request = httptest.NewRequest(http.MethodPost, "/results/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer not-a-valid-key")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test read key (vs delete/write)
	t.Log("Testing read key.")
	request = httptest.NewRequest(http.MethodPost, "/results/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test different account's key
	t.Log("Testing different account's key.")
	request = httptest.NewRequest(http.MethodPost, "/results/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["write"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid authorization header
	t.Log("Testing invalid authorization header.")
	request = httptest.NewRequest(http.MethodPost, "/results/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "not-a-valid-auth-header")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test bad request
	t.Log("Testing bad request.")
	request = httptest.NewRequest(http.MethodPost, "/results/add", strings.NewReader("////"))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete2"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddResults(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test without slug/other info
	t.Log("Testing no slug.")
	request = httptest.NewRequest(http.MethodPost, "/results/add", strings.NewReader("{}"))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete2"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddResults(c)) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
	// Test wrong content type
	t.Log("Testing wrong content type.")
	request = httptest.NewRequest(http.MethodPost, "/results/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMETextHTML)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete2"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddResults(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test a valid request with a write key
	t.Log("Testing valid write key.")
	request = httptest.NewRequest(http.MethodPost, "/results/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["write2"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.AddResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, len(results), resp.Count)
		}
	}
	// verify add results adds information
	t.Log("Verifying information was added.")
	uploaded, err := database.GetResults(eventYear.Identifier, 0, 0)
	if assert.NoError(t, err) {
		found := 0
		for _, res := range uploaded {
			for _, inner := range results {
				if res == withEventType(inner) {
					found++
				}
			}
		}
		assert.Equal(t, found, len(results))
	}
	for ix := range results {
		results[ix].Seconds = results[ix].Seconds + 2
	}
	// Test a valid request with a delete key
	t.Log("Testing valid write key.")
	body, err = json.Marshal(types.AddResultsRequest{
		Slug:    variables.events["event2"].Slug,
		Year:    "2023",
		Results: results,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete2"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.AddResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, len(results), resp.Count)
		}
	}
	t.Log("Verifying information was updated.")
	uploaded, err = database.GetResults(eventYear.Identifier, 0, 0)
	if assert.NoError(t, err) {
		found := 0
		for _, res := range uploaded {
			for _, inner := range results {
				if res == withEventType(inner) {
					found++
				}
			}
		}
		assert.Equal(t, found, len(results))
	}
	// Test invalid event
	t.Log("Testing invalid event.")
	body, err = json.Marshal(types.AddResultsRequest{
		Slug:    "invalid event",
		Year:    "2023",
		Results: results,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete2"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddResults(c)) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
	// Test valid event invalid year
	t.Log("Testing valid event invalid year.")
	body, err = json.Marshal(types.AddResultsRequest{
		Slug:    variables.events["event2"].Slug,
		Year:    "invalid-year",
		Results: results,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete2"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddResults(c)) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
	// Test invalid host
	t.Log("Testing invalid host.")
	request = httptest.NewRequest(http.MethodPost, "/results/add", strings.NewReader(""))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test validation - Bib
	t.Log("Test validation check - Bib.")
	results[0].Bib = ""
	body, err = json.Marshal(types.AddResultsRequest{
		Slug:    variables.events["event2"].Slug,
		Year:    "2023",
		Results: results,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete2"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.AddResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, len(results)-1, resp.Count)
		}
	}
	// Test validation - First
	t.Log("Test validation check - First.")
	results[0].Bib = "55235"
	results[0].First = ""
	body, err = json.Marshal(types.AddResultsRequest{
		Slug:    variables.events["event2"].Slug,
		Year:    "2023",
		Results: results,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete2"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.AddResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, len(results), resp.Count)
		}
	}
	// Test validation - Last
	t.Log("Test validation check - Last.")
	results[0].First = "John"
	results[0].Last = ""
	body, err = json.Marshal(types.AddResultsRequest{
		Slug:    variables.events["event2"].Slug,
		Year:    "2023",
		Results: results,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete2"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.AddResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, len(results), resp.Count)
		}
	}
	// Test validation - Age1 (age is now allowed to be any integer)
	t.Log("Test validation check - Age1.")
	results[0].Last = "Smith-Johnson"
	results[0].Age = -1
	body, err = json.Marshal(types.AddResultsRequest{
		Slug:    variables.events["event2"].Slug,
		Year:    "2023",
		Results: results,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete2"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.AddResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, len(results), resp.Count)
		}
	}
	// Test validation - Age2 - age is allowed to be any integer
	t.Log("Test validation check - Age2.")
	results[0].Age = 135
	body, err = json.Marshal(types.AddResultsRequest{
		Slug:    variables.events["event2"].Slug,
		Year:    "2023",
		Results: results,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete2"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.AddResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, len(results), resp.Count)
		}
	}
	// Test validation - Seconds
	t.Log("Test validation check - Seconds.")
	results[0].Age = 13
	results[0].Seconds = -100
	body, err = json.Marshal(types.AddResultsRequest{
		Slug:    variables.events["event2"].Slug,
		Year:    "2023",
		Results: results,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete2"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.AddResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, len(results)-1, resp.Count)
		}
	}
	// Test validation - ChipSeconds
	t.Log("Test validation check - ChipSeconds.")
	results[0].Seconds = 300
	results[0].ChipSeconds = -51
	body, err = json.Marshal(types.AddResultsRequest{
		Slug:    variables.events["event2"].Slug,
		Year:    "2023",
		Results: results,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete2"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.AddResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, len(results)-1, resp.Count)
		}
	}
	// Test validation - Location
	t.Log("Test validation check - Location.")
	results[0].ChipSeconds = -51
	results[0].Location = ""
	body, err = json.Marshal(types.AddResultsRequest{
		Slug:    variables.events["event2"].Slug,
		Year:    "2023",
		Results: results,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete2"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.AddResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, len(results)-1, resp.Count)
		}
	}
	// Test validation - Occurence
	t.Log("Test validation check - Occurence.")
	results[0].Location = "Start/Finish"
	results[0].Occurence = -1
	body, err = json.Marshal(types.AddResultsRequest{
		Slug:    variables.events["event2"].Slug,
		Year:    "2023",
		Results: results,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete2"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.AddResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, len(results)-1, resp.Count)
		}
	}
	// Test validation - Gender
	t.Log("Test validation check - Gender.")
	results[0].Occurence = 1
	results[0].Gender = ""
	body, err = json.Marshal(types.AddResultsRequest{
		Slug:    variables.events["event2"].Slug,
		Year:    "2023",
		Results: results,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/results/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete2"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.AddResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, len(results)-1, resp.Count)
		}
	}
}

func TestDeleteResults(t *testing.T) {
	// DELETE, /results/delete
	variables, finalize := setupTests(t)
	defer finalize(t)
	e := echo.New()
	h := Handler{}
	h.Setup()
	// Test no key
	t.Log("Testing no key given.")
	year := variables.eventYears["event2"]["2021"].Year
	body, err := json.Marshal(types.GetResultsRequest{
		Slug: variables.events["event2"].Slug,
		Year: &year,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request := httptest.NewRequest(http.MethodDelete, "/results/delete", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response := httptest.NewRecorder()
	c := e.NewContext(request, response)
	if assert.NoError(t, h.DeleteResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test expired key
	t.Log("Testing expired key.")
	request = httptest.NewRequest(http.MethodDelete, "/results/delete", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["expired"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.DeleteResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid key
	t.Log("Testing invalid key.")
	request = httptest.NewRequest(http.MethodDelete, "/results/delete", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer not-a-valid-key")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.DeleteResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test read key
	t.Log("Testing read key.")
	request = httptest.NewRequest(http.MethodDelete, "/results/delete", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["read"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.DeleteResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test different account's key
	t.Log("Testing different account's key.")
	request = httptest.NewRequest(http.MethodDelete, "/results/delete", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["write"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.DeleteResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid authorization header
	t.Log("Testing invalid authorization header.")
	request = httptest.NewRequest(http.MethodDelete, "/results/delete", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "not-a-valid-auth-header")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.DeleteResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test bad request
	t.Log("Testing bad request.")
	request = httptest.NewRequest(http.MethodDelete, "/results/delete", strings.NewReader("////"))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete2"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.DeleteResults(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test without slug/other info
	t.Log("Testing no slug.")
	request = httptest.NewRequest(http.MethodDelete, "/results/delete", strings.NewReader("{}"))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete2"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.DeleteResults(c)) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
	// Test wrong content type
	t.Log("Testing wrong content type.")
	request = httptest.NewRequest(http.MethodDelete, "/results/delete", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMETextHTML)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete2"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.DeleteResults(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// Test write key
	// verify information is there to delete
	t.Log("Verifying information before deletion.")
	deleted, err := database.GetResults(variables.eventYears["event2"]["2021"].Identifier, 0, 0)
	if assert.NoError(t, err) {
		assert.Equal(t, len(variables.results["event2"]["2021"]), len(deleted))
	}
	t.Log("Testing write key.")
	request = httptest.NewRequest(http.MethodDelete, "/results/delete", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["write2"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.DeleteResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.AddResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, len(deleted), resp.Count)
		}
	}
	// verify delete remotes information
	t.Log("Verifying information was deleted.")
	deleted, err = database.GetResults(variables.eventYears["event2"]["2021"].Identifier, 0, 0)
	if assert.NoError(t, err) {
		assert.Equal(t, 0, len(deleted))
	}
	// Test a delete request
	// verify information is there to delete
	t.Log("Verifying information before deletion.")
	deleted, err = database.GetResults(variables.eventYears["event2"]["2020"].Identifier, 0, 0)
	if assert.NoError(t, err) {
		assert.Equal(t, len(variables.results["event2"]["2020"]), len(deleted))
	}
	year = variables.eventYears["event2"]["2020"].Year
	body, err = json.Marshal(types.GetResultsRequest{
		Slug: variables.events["event2"].Slug,
		Year: &year,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	t.Log("Testing delete key.")
	request = httptest.NewRequest(http.MethodDelete, "/results/delete", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete2"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.DeleteResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.AddResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, len(deleted), resp.Count)
		}
	}
	// verify delete remotes information
	t.Log("Verifying information was deleted.")
	deleted, err = database.GetResults(variables.eventYears["event2"]["2020"].Identifier, 0, 0)
	if assert.NoError(t, err) {
		assert.Equal(t, 0, len(deleted))
	}
	// Test valid request with distance
	// verify information is there to delete
	t.Log("Verifying information before deletion.")
	deleted, err = database.GetResults(variables.eventYears["event2"]["2019"].Identifier, 0, 0)
	if assert.NoError(t, err) {
		assert.Equal(t, len(variables.results["event2"]["2019"]), len(deleted))
	}
	year = variables.eventYears["event2"]["2019"].Year
	dist := "1 Mile"
	body, err = json.Marshal(types.GetResultsRequest{
		Slug:     variables.events["event2"].Slug,
		Year:     &year,
		Distance: &dist,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	t.Log("Testing delete key.")
	request = httptest.NewRequest(http.MethodDelete, "/results/delete", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete2"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.DeleteResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.AddResultsResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			assert.Equal(t, 3, resp.Count)
		}
	}
	// verify delete remotes information
	t.Log("Verifying information was deleted.")
	deleted, err = database.GetResults(variables.eventYears["event2"]["2019"].Identifier, 0, 0)
	if assert.NoError(t, err) {
		assert.Equal(t, 2, len(deleted))
	}
	// Test invalid event
	t.Log("Testing invalid event.")
	body, err = json.Marshal(types.GetResultsRequest{
		Slug: "invalid event",
		Year: &year,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodDelete, "/results/delete", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete2"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.DeleteResults(c)) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
	// Test valid event invalid year
	t.Log("Testing valid event invalid year.")
	year = "invalid-year"
	body, err = json.Marshal(types.GetResultsRequest{
		Slug: variables.events["event2"].Slug,
		Year: &year,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodDelete, "/results/delete", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete2"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.DeleteResults(c)) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
	// Test invalid host
	t.Log("Testing invalid host.")
	request = httptest.NewRequest(http.MethodDelete, "/results/delete", strings.NewReader(""))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["delete"])
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.DeleteResults(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
}


func TestAddResultsSortsDnfAndDnsLast(t *testing.T) {
	// POST, /results/add
	variables, finalize := setupTests(t)
	defer finalize(t)
	e := echo.New()
	h := Handler{}
	h.Setup()
	eventYear, err := database.AddEventYear(types.EventYear{
		EventIdentifier: variables.events["event2"].Identifier,
		Year:            "2024",
		DateTime:        time.Date(2024, 04, 05, 11, 0, 0, 0, time.Local),
		DaysAllowed:     1,
		RankingType:     "chip",
	})
	assert.NoError(t, err)
	result := func(bib string, resultType int, seconds int) types.Result {
		return types.Result{
			PersonId:    "person-" + bib,
			Bib:         bib,
			First:       "Runner",
			Last:        bib,
			Distance:    "5K",
			Seconds:     seconds,
			ChipSeconds: seconds,
			Segment:     "Finish",
			Location:    "Finish",
			Occurence:   1,
			Finish:      true,
			Type:        resultType,
		}
	}
	results := []types.Result{
		result("dns", 31, 0),
		result("dnf", 30, 0),
		result("old-dnf", 3, 0),
		result("finisher", 0, 1500),
	}
	body, err := json.Marshal(types.AddResultsRequest{
		Slug:    variables.events["event2"].Slug,
		Year:    "2024",
		Results: results,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/results/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["write2"])
	response := httptest.NewRecorder()
	c := e.NewContext(request, response)
	if assert.NoError(t, h.AddResults(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
	}
	uploaded, err := database.GetResults(eventYear.Identifier, 0, 0)
	if assert.NoError(t, err) && assert.Len(t, uploaded, len(results)) {
		// Results come back ordered by seconds, so the finisher must be first.
		assert.Equal(t, "finisher", uploaded[0].Bib)
		for _, res := range uploaded[1:] {
			assert.Equal(t, 1000000, res.Seconds, "result %s should sort last", res.Bib)
		}
	}
}

func TestAddResultsKeepsHowEachResultIsScored(t *testing.T) {
	// POST, /results/add
	variables, finalize := setupTests(t)
	defer finalize(t)
	e := echo.New()
	h := Handler{}
	h.Setup()
	upload := func(eventType string, year string, results []types.Result) []types.Result {
		t.Helper()
		event := variables.events["event2"]
		event.Type = eventType
		assert.NoError(t, database.UpdateEvent(event))
		eventYear, err := database.AddEventYear(types.EventYear{
			EventIdentifier: event.Identifier,
			Year:            year,
			DateTime:        time.Date(2024, 04, 05, 11, 0, 0, 0, time.Local),
			DaysAllowed:     1,
			RankingType:     "chip",
		})
		assert.NoError(t, err)
		body, err := json.Marshal(types.AddResultsRequest{Slug: event.Slug, Year: year, Results: results})
		if err != nil {
			t.Fatalf("Error encoding request body into json object: %v", err)
		}
		request := httptest.NewRequest(http.MethodPost, "/results/add", strings.NewReader(string(body)))
		request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		request.Header.Set(echo.HeaderAuthorization, "Bearer "+variables.knownValues["write2"])
		response := httptest.NewRecorder()
		if assert.NoError(t, h.AddResults(e.NewContext(request, response))) {
			assert.Equal(t, http.StatusOK, response.Code)
		}
		uploaded, err := database.GetResults(eventYear.Identifier, 0, 0)
		assert.NoError(t, err)
		return uploaded
	}
	result := func(bib string, distanceType string) types.Result {
		return types.Result{PersonId: "person-" + bib, Bib: bib, Distance: bib, Seconds: 1500, Location: "Finish",
			Occurence: 1, Finish: true, DistanceType: distanceType}
	}
	typesOf := func(results []types.Result) map[string]string {
		output := make(map[string]string)
		for _, res := range results {
			output[res.Bib] = res.DistanceType
		}
		return output
	}

	// A mixed event says how each result is scored. Anything else isn't a way to score a distance.
	mixed := upload("mixed", "2030", []types.Result{result("5k", "distance"), result("6hr", "time"), result("odd", "laps")})
	assert.Equal(t, map[string]string{"5k": "distance", "6hr": "time"}, typesOf(mixed))

	// Older desktop apps don't say, so results take the event's type.
	timed := upload("time", "2031", []types.Result{result("6hr", "")})
	assert.Equal(t, map[string]string{"6hr": "time"}, typesOf(timed))
	// A result without a type in a mixed event can only be distance based.
	unsaid := upload("mixed", "2032", []types.Result{result("5k", "")})
	assert.Equal(t, map[string]string{"5k": "distance"}, typesOf(unsaid))
}

// withEventType Gets a result as it's stored when it was sent without a type: event2 scores by distance.
func withEventType(res types.Result) types.Result {
	res.DistanceType = "distance"
	return res
}
