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

/*
	Responses
*/

// GetEventsResponse Struct used for the response of a Get Events request.
type GetEventsResponse struct {
	Events []Event `json:"events"`
}

// EventWithYears is an event and every one of its years.
type EventWithYears struct {
	Event Event       `json:"event"`
	Years []EventYear `json:"years"`
}

// GetEventsWithYearsResponse is the account's events, each with every one of its years.
type GetEventsWithYearsResponse struct {
	Events []EventWithYears `json:"events"`
}

// GetEventResponse Struct used for the response of a Get Event request.
type GetEventResponse struct {
	Event        Event               `json:"event"`
	EventYears   []EventYear         `json:"event_years"`
	Year         *EventYear          `json:"year"`
	Results      map[string][]Result `json:"results"`
	Participants []ResultParticipant `json:"participants"`
}

// ModifyEventResponse Struct used for the response of a Add/Update Event request.
type ModifyEventResponse struct {
	Event Event `json:"event"`
}

/*
	Requests
*/

// GetEventRequest Struct used for the request to get a single Event.
type GetEventRequest struct {
	Slug string `json:"slug"`
}

// GetEventsRequest Struct used for the request for multiple events.  If an account email is specified it pulls all events
// associated with that account, otherwise it pulls all non-restricted events. Used only for JWT restricted endpoints.
type GetREventsRequest struct {
	Email *string `json:"account_email,omitempty"`
}

// AddEventRequest Struct used for the request to Add an Event.
type AddEventRequest struct {
	Email *string `json:"account_email,omitempty"`
	Event Event   `json:"event"`
}

// UpdateEventRequest Struct used for the request to Update an Event.
type UpdateEventRequest struct {
	Event Event `json:"event"`
}

// DeleteEventRequest Struct used for the request to Delete an Event.
type DeleteEventRequest struct {
	Slug string `json:"slug"`
}

