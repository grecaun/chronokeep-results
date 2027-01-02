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

package types

import (
	"errors"
	"time"
	// So time zones are known on servers that don't have a list of them.
	_ "time/tzdata"

	"github.com/go-playground/validator/v10"
)

// EventYear is a structure holding information about a specific year related to an
// Event
type EventYear struct {
	Identifier      int64     `json:"-"`
	EventIdentifier int64     `json:"-"`
	Year            string    `json:"year"`
	DateTime        time.Time `json:"date_time"`
	DaysAllowed     int       `json:"days_allowed"`
	RankingType     string    `json:"ranking_type"`
	// The IANA name of the time zone the race is in, such as America/New_York, or blank if it isn't known.
	TimeZone string `json:"time_zone"`
}

type EventYearVers1 struct {
	Year     string    `json:"year"`
	DateTime time.Time `json:"date_time"`
}

// RequestYear is an event year sent to the API. A "live" value may still be sent by older
// clients; it's ignored, since pages work out whether a race is live from its results.
type RequestYear struct {
	Year        string `json:"year" validate:"required"`
	DateTime    string `json:"date_time"`
	DaysAllowed int    `json:"days_allowed"`
	RankingType string `json:"ranking_type" validate:"omitempty,oneof=gun chip mixed"`
	// Nil when it isn't sent, as older clients don't. Updating a year without one keeps what it has.
	TimeZone *string `json:"time_zone"`
}

type AllEventYear struct {
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Year        string    `json:"year"`
	DateTime    time.Time `json:"date_time"`
	DaysAllowed int       `json:"days_allowed"`
	RankingType string    `json:"ranking_type"`
	TimeZone    string    `json:"time_zone"`
}

func (e *EventYear) ConvertToVers1() EventYearVers1 {
	return EventYearVers1{
		Year:     e.Year,
		DateTime: e.DateTime,
	}
}

func (e *EventYear) Equals(other *EventYear) bool {
	return e.Year == other.Year &&
		e.DateTime.Equal(other.DateTime) &&
		e.DaysAllowed == other.DaysAllowed &&
		e.RankingType == other.RankingType &&
		e.TimeZone == other.TimeZone
}

func (e *EventYear) EqualsAll(other *AllEventYear) bool {
	return e.Year == other.Year &&
		e.DateTime.Equal(other.DateTime) &&
		e.DaysAllowed == other.DaysAllowed &&
		e.RankingType == other.RankingType &&
		e.TimeZone == other.TimeZone
}

// Validate Ensures valid data in the structure.
func (e *EventYear) Validate(validate *validator.Validate) error {
	if !validYear(e.Year) {
		return errors.New("invalid year (only numbers and - allowed)")
	}
	return validate.Struct(e)
}

// Validate Ensures valid data in the structure: a year, a date that can be read, days allowed that
// aren't negative, and a known ranking type and time zone, if they're given.
func (e *RequestYear) Validate(validate *validator.Validate) error {
	if !validYear(e.Year) {
		return errors.New("invalid year (only numbers and - allowed)")
	}
	if _, ok := e.parseDateTime(); !ok {
		return errors.New("invalid date")
	}
	if e.DaysAllowed < 0 {
		return errors.New("days allowed can't be negative")
	}
	if !validTimeZone(e.GetTimeZone("")) {
		return errors.New("unknown time zone")
	}
	return validate.Struct(e)
}

// ToYear Turns a RequestYear into a year object.
func (e RequestYear) ToYear() EventYear {
	return EventYear{
		Year:        e.Year,
		DateTime:    e.GetDateTime(),
		DaysAllowed: e.DaysAllowed,
		RankingType: e.RankingType,
		TimeZone:    e.GetTimeZone(""),
	}
}

// GetTimeZone Gets the time zone that was sent, or the one given if it wasn't.
func (e RequestYear) GetTimeZone(current string) string {
	if e.TimeZone == nil {
		return current
	}
	return *e.TimeZone
}

// validTimeZone says whether a time zone is blank or one that's known. Go takes Local as the server's own.
func validTimeZone(name string) bool {
	_, err := time.LoadLocation(name)
	return err == nil && name != "Local"
}

// GetDateTime Gets a time.Time object from the RequestYear. Falls back to the current time
// if the DateTime value cannot be parsed.
func (e RequestYear) GetDateTime() time.Time {
	if d, ok := e.parseDateTime(); ok {
		return d
	}
	return time.Now()
}

// parseDateTime reads DateTime in any of the formats the API takes, and says whether it could.
func (e RequestYear) parseDateTime() (time.Time, bool) {
	for _, layout := range []string{
		time.RFC3339,
		"2006/01/02 15:04:05 -07:00",
		"2006/01/02 15:04:05",
	} {
		if d, err := time.Parse(layout, e.DateTime); err == nil {
			return d, true
		}
	}
	return time.Time{}, false
}

