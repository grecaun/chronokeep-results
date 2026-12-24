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

// callCourses sends a request through the real routes, so it also checks that they're there.
func callCourses(t *testing.T, e *echo.Echo, method, path, key, contentType string, body any) *httptest.ResponseRecorder {
	t.Helper()
	sent, isString := body.(string)
	if !isString {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("Error encoding request body into json object: %v", err)
		}
		sent = string(encoded)
	}
	request := httptest.NewRequest(method, path, strings.NewReader(sent))
	request.Header.Set(echo.HeaderContentType, contentType)
	if len(key) > 0 {
		request.Header.Set(echo.HeaderAuthorization, key)
	}
	response := httptest.NewRecorder()
	e.ServeHTTP(response, request)
	return response
}

func TestCourses(t *testing.T) {
	variables, finalize := setupTests(t)
	defer finalize(t)
	e := echo.New()
	h := Handler{}
	h.Setup()
	h.Bind(e.Group(""))
	slug := variables.events["event2"].Slug
	year := variables.eventYears["event2"]["2020"].Year
	json := echo.MIMEApplicationJSON
	add := types.AddCoursesRequest{
		Slug: slug,
		Year: year,
		Distances: []types.Distance{
			{Name: "50K", Certification: "WA1", DistanceValue: 50, DistanceUnit: "km"},
			{Name: "Fun Run", DistanceValue: 1.5, DistanceUnit: "mi"},
		},
		Segments: []types.Segment{{Location: "Aid 1", DistanceName: "50K", Name: "Aid 1", DistanceValue: 12.5, DistanceUnit: "km"}},
		Courses:  []types.Course{{DistanceName: "50K", GPX: "<gpx/>"}},
	}
	find := types.GetCoursesRequest{Slug: slug, Year: &year}
	remove := types.DeleteCoursesRequest{Slug: slug, Year: year}
	check := func(distances, segments, courses int) types.GetCoursesResponse {
		t.Helper()
		var output types.GetCoursesResponse
		response := callCourses(t, e, http.MethodPost, "/courses", "Bearer "+variables.knownValues["read"], json, find)
		assert.Equal(t, http.StatusOK, response.Code)
		assert.NoError(t, unmarshal(response, &output))
		assert.Equal(t, distances, len(output.Distances))
		assert.Equal(t, segments, len(output.Segments))
		assert.Equal(t, courses, len(output.Courses))
		return output
	}
	write := "Bearer " + variables.knownValues["write2"]
	assert.Equal(t, http.StatusOK, callCourses(t, e, http.MethodDelete, "/courses/delete", write, json, remove).Code)
	check(0, 0, 0)

	// Only a key of the event's account that can write gets to change them.
	for _, route := range []struct {
		method, path string
		body         any
	}{
		{http.MethodPost, "/courses/add", add},
		{http.MethodDelete, "/courses/delete", remove},
	} {
		for name, key := range map[string]string{
			"no key":          "",
			"bad header":      "not-a-valid-auth-header",
			"unknown key":     "Bearer not-a-valid-key",
			"expired key":     "Bearer " + variables.knownValues["expired"],
			"read key":        "Bearer " + variables.knownValues["read"],
			"another account": "Bearer " + variables.knownValues["write"],
		} {
			assert.Equal(t, http.StatusUnauthorized, callCourses(t, e, route.method, route.path, key, json, route.body).Code, route.path+" "+name)
		}
		assert.Equal(t, http.StatusBadRequest, callCourses(t, e, route.method, route.path, write, json, "////").Code)
		assert.Equal(t, http.StatusBadRequest, callCourses(t, e, route.method, route.path, write, echo.MIMETextHTML, route.body).Code)
		assert.Equal(t, http.StatusNotFound, callCourses(t, e, route.method, route.path, write, json, "{}").Code)
	}
	assert.Equal(t, http.StatusUnauthorized, callCourses(t, e, http.MethodPost, "/courses", "", json, find).Code)
	assert.Equal(t, http.StatusNotFound, callCourses(t, e, http.MethodPost, "/courses", write, json, "{}").Code)
	check(0, 0, 0)

	assert.Equal(t, http.StatusOK, callCourses(t, e, http.MethodPost, "/courses/add", write, json, add).Code)
	saved := check(2, 1, 1)
	for i, dist := range add.Distances {
		assert.True(t, dist.Equals(saved.Distances[i]))
	}
	assert.True(t, add.Segments[0].Equals(saved.Segments[0]))
	assert.True(t, add.Courses[0].Equals(saved.Courses[0]))

	// One that isn't valid stops the rest, so nothing goes missing.
	for name, change := range map[string]func(bad *types.AddCoursesRequest){
		"distance": func(bad *types.AddCoursesRequest) { bad.Distances = []types.Distance{{Certification: "No name"}} },
		"length": func(bad *types.AddCoursesRequest) {
			bad.Distances = []types.Distance{{Name: "50K", DistanceValue: -1, DistanceUnit: "km"}}
		},
		"segment":   func(bad *types.AddCoursesRequest) { bad.Segments = []types.Segment{{Name: "No location"}} },
		"course":    func(bad *types.AddCoursesRequest) { bad.Courses = []types.Course{{DistanceName: "50K"}} },
		"too large": func(bad *types.AddCoursesRequest) { bad.Courses = []types.Course{{DistanceName: "50K", GPX: strings.Repeat("x", 4000001)}} },
	} {
		bad := add
		change(&bad)
		assert.Equal(t, http.StatusBadRequest, callCourses(t, e, http.MethodPost, "/courses/add", write, json, bad).Code, name)
		check(2, 1, 1)
	}

	// What isn't sent again is taken off.
	add.Distances = add.Distances[:1]
	add.Segments = nil
	add.Courses = nil
	assert.Equal(t, http.StatusOK, callCourses(t, e, http.MethodPost, "/courses/add", write, json, add).Code)
	check(1, 0, 0)
	assert.Equal(t, http.StatusOK, callCourses(t, e, http.MethodDelete, "/courses/delete", write, json, remove).Code)
	check(0, 0, 0)
}

// The person page only gets the course when it asks for it, since live updates don't need it again.
func TestBibResultsCourse(t *testing.T) {
	variables, finalize := setupTests(t)
	defer finalize(t)
	e := echo.New()
	h := Handler{}
	h.Setup()
	h.Bind(e.Group(""))
	year := variables.eventYears["event1"]["2021"]
	find := types.GetBibResultsRequest{Slug: variables.events["event1"].Slug, Year: year.Year, Bib: variables.results["event1"]["2021"][0].Bib}
	get := func() types.GetBibResultsResponse {
		t.Helper()
		var output types.GetBibResultsResponse
		response := callCourses(t, e, http.MethodPost, "/results/bib", "Bearer "+variables.knownValues["read"], echo.MIMEApplicationJSON, find)
		assert.Equal(t, http.StatusOK, response.Code)
		assert.NoError(t, unmarshal(response, &output))
		assert.NotNil(t, output.Person)
		return output
	}
	find.Course = true
	person := get()
	assert.Nil(t, person.Course)
	assert.NoError(t, database.ReplaceCourses(year.Identifier, nil, nil, []types.Course{
		{DistanceName: person.Person.Distance, GPX: "<gpx/>"},
		{DistanceName: "Another Distance", GPX: "<gpx>other</gpx>"},
	}))
	if course := get().Course; assert.NotNil(t, course) {
		assert.Equal(t, person.Person.Distance, course.DistanceName)
		assert.Equal(t, "<gpx/>", course.GPX)
	}
	find.Course = false
	assert.Nil(t, get().Course)
}

func unmarshal(response *httptest.ResponseRecorder, output any) error {
	return json.Unmarshal(response.Body.Bytes(), output)
}
