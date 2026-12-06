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
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
)

// The desktop app's 1.9 builds (last v1.9.10) are still out there and talk to this API. These tests send the
// requests exactly as 1.9.10 writes them and check that every response can still be read by it. The structs below
// copy 1.9.10's C# classes: a string there takes a string or null, while a number or true/false can't be null.

type v19Event struct {
	Name             string `json:"name"`
	CertificateName  string `json:"cert_name"`
	Slug             string `json:"slug"`
	Website          string `json:"website"`
	Image            string `json:"image"`
	ContactEmail     string `json:"contact_email"`
	AccessRestricted bool   `json:"access_restricted"`
	Type             string `json:"type"`
	RecentTime       string `json:"recent_time"`
}

type v19EventYear struct {
	Year        string `json:"year"`
	DateTime    string `json:"date_time"`
	Live        bool   `json:"live"`
	DaysAllowed int    `json:"days_allowed"`
	RankingType string `json:"ranking_type"`
}

type v19Person struct {
	Identifier string `json:"id"`
	Bib        string `json:"bib"`
	First      string `json:"first"`
	Last       string `json:"last"`
	Birthdate  string `json:"birthdate"`
	Gender     string `json:"gender"`
	AgeGroup   string `json:"age_group"`
	Distance   string `json:"distance"`
	Anonymous  bool   `json:"anonymous"`
	SMSEnabled bool   `json:"sms_enabled"`
	Mobile     string `json:"mobile"`
	Apparel    string `json:"apparel"`
}

type v19Segment struct {
	Location      string  `json:"location"`
	DistanceName  string  `json:"distance_name"`
	Name          string  `json:"name"`
	DistanceValue float64 `json:"distance_value"`
	DistanceUnit  string  `json:"distance_unit"`
	GPS           string  `json:"gps"`
	MapLink       string  `json:"map_link"`
}

type v19Distance struct {
	Name          string `json:"name"`
	Certification string `json:"certification"`
}

type v19BibChip struct {
	Bib  string `json:"bib"`
	Chip string `json:"chip"`
}

type v19SmsSubscription struct {
	Bib   string `json:"bib"`
	First string `json:"first"`
	Last  string `json:"last"`
	Phone string `json:"phone"`
}

type v19GetEventsResponse struct {
	Events []v19Event `json:"events"`
}

type v19GetEventResponse struct {
	Event        v19Event       `json:"event"`
	EventYears   []v19EventYear `json:"event_years"`
	Year         v19EventYear   `json:"year"`
	Participants []v19Person    `json:"participants"`
}

type v19ModifyEventResponse struct {
	Event v19Event `json:"event"`
}

type v19GetEventYearsResponse struct {
	EventYears []v19EventYear `json:"years"`
}

type v19EventYearResponse struct {
	Event     v19Event     `json:"event"`
	EventYear v19EventYear `json:"event_year"`
}

type v19CountResponse struct {
	Count int64 `json:"count"`
}

type v19GetParticipantsResponse struct {
	Event        v19Event     `json:"event"`
	Year         v19EventYear `json:"year"`
	Participants []v19Person  `json:"participants"`
}

type v19GetBibChipsResponse struct {
	BibChips []v19BibChip `json:"bib_chips"`
}

type v19GetSmsSubscriptionsResponse struct {
	Subscriptions []v19SmsSubscription `json:"subscriptions"`
}

type v19SegmentsResponse struct {
	Segments []v19Segment `json:"segments"`
}

type v19GetDistancesResponse struct {
	Distances []v19Distance `json:"distances"`
}

type v19BannedPhonesResponse struct {
	Phones []string `json:"phones"`
}

type v19BannedEmailsResponse struct {
	Emails []string `json:"emails"`
}

// v19Reads checks 1.9.10 could read a response into the given class: everything it reads is there, nothing has the
// wrong kind of value, and no number or true/false is null.
func v19Reads(t *testing.T, path string, body []byte, class any) {
	t.Helper()
	var raw any
	if !assert.NoError(t, json.Unmarshal(body, &raw), path) {
		return
	}
	v19Value(t, path, raw, reflect.TypeOf(class), true)
	assert.NoError(t, json.Unmarshal(body, class), path)
}

func v19Value(t *testing.T, path string, value any, class reflect.Type, required bool) {
	t.Helper()
	if value == nil {
		switch class.Kind() {
		case reflect.String, reflect.Slice, reflect.Ptr:
		default:
			assert.Fail(t, fmt.Sprintf("%s is null, which 1.9.10 can't read as %v", path, class))
		}
		return
	}
	switch class.Kind() {
	case reflect.Ptr:
		v19Value(t, path, value, class.Elem(), required)
	case reflect.Struct:
		object, ok := value.(map[string]any)
		if !assert.True(t, ok, "%s should be an object", path) {
			return
		}
		for i := 0; i < class.NumField(); i++ {
			field := class.Field(i)
			name := strings.Split(field.Tag.Get("json"), ",")[0]
			fieldValue, found := object[name]
			// The top level of a response is what 1.9.10 reads straight away, so it has to be there.
			if !found {
				if required {
					assert.Fail(t, fmt.Sprintf("%s.%s is missing", path, name))
				}
				continue
			}
			v19Value(t, path+"."+name, fieldValue, field.Type, false)
		}
	case reflect.Slice:
		list, ok := value.([]any)
		if !assert.True(t, ok, "%s should be a list", path) {
			return
		}
		for i, item := range list {
			v19Value(t, fmt.Sprintf("%s[%d]", path, i), item, class.Elem(), false)
		}
	case reflect.String:
		_, ok := value.(string)
		assert.True(t, ok, "%s should be text, not %v", path, value)
	case reflect.Bool:
		_, ok := value.(bool)
		assert.True(t, ok, "%s should be true or false, not %v", path, value)
	case reflect.Int, reflect.Int64:
		number, ok := value.(float64)
		assert.True(t, ok && number == float64(int64(number)), "%s should be a whole number, not %v", path, value)
	case reflect.Float64:
		_, ok := value.(float64)
		assert.True(t, ok, "%s should be a number, not %v", path, value)
	}
}

// TestV19DesktopStillWorks runs a race the way the 1.9.10 desktop app does: link an event and year, send the
// distances, segments, participants and chips, upload results, read it all back, then delete it.
func TestV19DesktopStillWorks(t *testing.T) {
	variables, finalize := setupTests(t)
	defer finalize(t)
	e := echo.New()
	h := Handler{}
	h.Setup()
	h.Bind(e.Group(""))
	// main.go adds the health check, and 1.9.10 takes a 200 or a 204 from it as healthy.
	e.Any("/health", func(c *echo.Context) error {
		return c.NoContent(http.StatusNoContent)
	})
	key := variables.knownValues["delete2"]

	send := func(method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		var reader *strings.Reader
		if body == "" {
			reader = strings.NewReader("")
		} else {
			reader = strings.NewReader(body)
		}
		request := httptest.NewRequest(method, "/"+path, reader)
		// 1.9.10 sends its body as StringContent(json, UTF8, "application/json").
		request.Header.Set(echo.HeaderContentType, "application/json; charset=utf-8")
		request.Header.Set(echo.HeaderAuthorization, "Bearer "+key)
		response := httptest.NewRecorder()
		e.ServeHTTP(response, request)
		assert.Equal(t, http.StatusOK, response.Code, "%s %s: %s", method, path, response.Body.String())
		return response
	}

	// 1.9.10 checks the API is up while it waits to upload.
	health := httptest.NewRecorder()
	e.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/health", nil))
	assert.Contains(t, []int{http.StatusOK, http.StatusNoContent}, health.Code)

	// Linking an event: 1.9.10 never sets recent_time, so it goes as null.
	event := `{"name":"V19 Race","cert_name":"","slug":"v19-race","website":"","image":"","contact_email":"",` +
		`"access_restricted":false,"type":"distance","recent_time":null}`
	v19Reads(t, "event/add", send(http.MethodPost, "event/add", `{"event":`+event+`}`).Body.Bytes(), &v19ModifyEventResponse{})
	updated := strings.Replace(event, `"cert_name":""`, `"cert_name":"V19"`, 1)
	v19Reads(t, "event/update", send(http.MethodPut, "event/update", `{"event":`+updated+`}`).Body.Bytes(), &v19ModifyEventResponse{})
	v19Reads(t, "event/my", send(http.MethodGet, "event/my", "").Body.Bytes(), &v19GetEventsResponse{})

	// Its dates are written as yyyy/MM/dd HH:mm:ss zzz, and it sends live, which this API doesn't keep.
	year := `{"year":"2026","date_time":"2026/06/15 08:00:00 -07:00","live":true,"days_allowed":1,"ranking_type":"gun"}`
	v19Reads(t, "event-year/add", send(http.MethodPost, "event-year/add", `{"slug":"v19-race","event_year":`+year+`}`).Body.Bytes(), &v19EventYearResponse{})
	chip := strings.Replace(year, `"gun"`, `"chip"`, 1)
	v19Reads(t, "event-year/update", send(http.MethodPut, "event-year/update", `{"slug":"v19-race","event_year":`+chip+`}`).Body.Bytes(), &v19EventYearResponse{})
	v19Reads(t, "event-year/event", send(http.MethodPost, "event-year/event", `{"slug":"v19-race"}`).Body.Bytes(), &v19GetEventYearsResponse{})
	v19Reads(t, "event-year", send(http.MethodPost, "event-year", `{"slug":"v19-race","year":"2026"}`).Body.Bytes(), &v19EventYearResponse{})
	v19Reads(t, "event", send(http.MethodPost, "event", `{"slug":"v19-race"}`).Body.Bytes(), &v19GetEventResponse{})

	// Distances only carry a certification; 1.9.10 has no distance types.
	distances := send(http.MethodPost, "distances/add", `{"slug":"v19-race","year":"2026","distances":[{"name":"5K","certification":"WA-12345"}]}`)
	var distancesResponse v19GetDistancesResponse
	v19Reads(t, "distances/add", distances.Body.Bytes(), &distancesResponse)
	assert.Len(t, distancesResponse.Distances, 1)

	segments := send(http.MethodPost, "segments/add", `{"slug":"v19-race","year":"2026","segments":[`+
		`{"location":"Mile 1","distance_name":"5K","name":"Mile 1","distance_value":1.0,"distance_unit":"mi","gps":null,"map_link":null}]}`)
	v19Reads(t, "segments/add", segments.Body.Bytes(), &v19SegmentsResponse{})

	// A participant's unset text goes as null.
	people := `{"slug":"v19-race","year":"2026","participants":[` +
		`{"id":"101","bib":"1","first":"Ann","last":"Runner","birthdate":"1990/01/02","gender":"Woman","age_group":"30-39","distance":"5K","anonymous":false,"sms_enabled":false,"mobile":null,"apparel":null},` +
		`{"id":"102","bib":"2","first":"Bo","last":"Runner","birthdate":"1985/05/06","gender":"Man","age_group":"40-49","distance":"5K","anonymous":true,"sms_enabled":true,"mobile":"5095551234","apparel":"M"}]}`
	var added v19CountResponse
	v19Reads(t, "participants/add", send(http.MethodPost, "participants/add", people).Body.Bytes(), &added)
	assert.Equal(t, int64(2), added.Count)
	var participants v19GetParticipantsResponse
	v19Reads(t, "participants", send(http.MethodPost, "participants", `{"slug":"v19-race","year":"2026","limit":50,"page":0}`).Body.Bytes(), &participants)
	assert.Len(t, participants.Participants, 2)

	v19Reads(t, "bibchips/add", send(http.MethodPost, "bibchips/add", `{"slug":"v19-race","year":"2026","bib_chips":[{"bib":"1","chip":"1001"},{"bib":"2","chip":"1002"}]}`).Body.Bytes(), &v19CountResponse{})
	var chips v19GetBibChipsResponse
	v19Reads(t, "bibchips", send(http.MethodPost, "bibchips", `{"slug":"v19-race","year":"2026"}`).Body.Bytes(), &chips)
	assert.Len(t, chips.BibChips, 2)

	// Results as APIResult writes them: a start, a split, a finish, an anonymous finish, and a DNF (type 30, time 0).
	result := func(id, bib, first, last, segment, location string, seconds, occurence, ranking int, finish bool, kind int, anonymous bool) string {
		return fmt.Sprintf(`{"person_id":"%s-ABC123","bib":"%s","first":"%s","last":"%s","age":36,"gender":"Woman","age_group":"30-39",`+
			`"distance":"5K","seconds":%d,"milliseconds":0,"chip_seconds":%d,"chip_milliseconds":0,"segment":"%s","location":"%s",`+
			`"occurence":%d,"ranking":%d,"age_ranking":%d,"gender_ranking":%d,"finish":%t,"type":%d,"anonymous":%t,`+
			`"local_time":"2026-06-15T08:25:00.0000000-07:00","division":"","division_ranking":-1}`,
			id, bib, first, last, seconds, seconds, segment, location, occurence, ranking, ranking, ranking, finish, kind, anonymous)
	}
	results := `{"slug":"v19-race","year":"2026","results":[` + strings.Join([]string{
		result("101", "1", "Ann", "Runner", "Start", "Start/Finish", 0, 0, -1, false, 0, false),
		result("101", "1", "Ann", "Runner", "Mile 1", "Mile 1", 480, 1, 1, false, 0, false),
		result("101", "1", "Ann", "Runner", "Finish", "Start/Finish", 1500, 1, 1, true, 0, false),
		result("102", "2", "", "", "Finish", "Start/Finish", 1600, 1, 2, true, 0, true),
		result("103", "3", "Cal", "Runner", "Finish", "Start/Finish", 0, 1, -1, true, 30, false),
	}, ",") + `]}`
	var uploaded v19CountResponse
	v19Reads(t, "results/add", send(http.MethodPost, "results/add", results).Body.Bytes(), &uploaded)
	assert.Equal(t, int64(5), uploaded.Count)
	// Uploading the same results again replaces them.
	v19Reads(t, "results/add", send(http.MethodPost, "results/add", results).Body.Bytes(), &uploaded)
	assert.Equal(t, int64(5), uploaded.Count)

	// 1.9.10 doesn't say how results are scored, so they're scored the way the event is.
	mult, err := database.GetEventAndYear("v19-race", "2026")
	if assert.NoError(t, err) && assert.NotNil(t, mult) {
		stored, err := database.GetResults(mult.EventYear.Identifier, 0, 0)
		if assert.NoError(t, err) && assert.Len(t, stored, 5) {
			for _, res := range stored {
				assert.Equal(t, "distance", res.DistanceType, res.Segment)
			}
		}
	}

	v19Reads(t, "sms", send(http.MethodPost, "sms", `{"slug":"v19-race","year":"2026"}`).Body.Bytes(), &v19GetSmsSubscriptionsResponse{})
	v19Reads(t, "blocked/phones/get", send(http.MethodGet, "blocked/phones/get", "").Body.Bytes(), &v19BannedPhonesResponse{})
	v19Reads(t, "blocked/emails/get", send(http.MethodGet, "blocked/emails/get", "").Body.Bytes(), &v19BannedEmailsResponse{})

	// Clearing things from the website.
	v19Reads(t, "results/delete distance", send(http.MethodDelete, "results/delete", `{"slug":"v19-race","year":"2026","distance":"5K"}`).Body.Bytes(), &v19CountResponse{})
	v19Reads(t, "results/delete", send(http.MethodDelete, "results/delete", `{"slug":"v19-race","year":"2026"}`).Body.Bytes(), &v19CountResponse{})
	v19Reads(t, "participants/delete", send(http.MethodDelete, "participants/delete", `{"slug":"v19-race","year":"2026"}`).Body.Bytes(), &v19CountResponse{})
	v19Reads(t, "bibchips/delete", send(http.MethodDelete, "bibchips/delete", `{"slug":"v19-race","year":"2026"}`).Body.Bytes(), &v19CountResponse{})
	v19Reads(t, "segments/delete", send(http.MethodDelete, "segments/delete", `{"slug":"v19-race","year":"2026"}`).Body.Bytes(), &v19CountResponse{})
	v19Reads(t, "distances/delete", send(http.MethodDelete, "distances/delete", `{"slug":"v19-race","year":"2026"}`).Body.Bytes(), &v19CountResponse{})
}
