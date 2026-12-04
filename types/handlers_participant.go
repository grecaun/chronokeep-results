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

// GetParticipantsResponse Struct used for the response of a Get Participants request.
type GetParticipantsResponse struct {
	Event        Event         `json:"event"`
	Year         EventYear     `json:"year"`
	Participants []Participant `json:"participants"`
}

// UpdateParticipantResponse Struct used for the response of an Update Participants request.
// Warnings say who else has a bib that was saved anyway, or that a second entry was made for
// someone sent again with a new bib.
type UpdateParticipantResponse struct {
	Participant Participant   `json:"participant"`
	Updated     []Participant `json:"updated_participants"`
	Warnings    []string      `json:"warnings"`
}

// UpdateParticipantsResponse Struct used for the response of an Update Participants request.
type UpdateParticipantsResponse struct {
	Participants []Participant `json:"participants"`
	Updated      []Participant `json:"updated_participants"`
	Warnings     []string      `json:"warnings"`
}

// AddResultsResponse Struct used for the response to an Add/Update/Delete Participants request.
type AddParticipantsResponse struct {
	Count   int           `json:"count"`
	Updated []Participant `json:"updated_participants"`
}

/*
	Requests
*/

// UpdateParticipantRequest Struct used to update a participant's information.
type UpdateParticipantRequest struct {
	Slug         string      `json:"slug"`
	Year         string      `json:"year"`
	Participant  Participant `json:"participant"`
	UpdatedAfter *int64      `json:"updated_after"`
}

type GetParticipantRequest struct {
	Slug       string `json:"slug"`
	Year       string `json:"year"`
	Identifier string `json:"person_id"`
}

// GetParticipantsRequest Struct used for the request to get participants for an event.
type GetParticipantsRequest struct {
	Slug         string  `json:"slug"`
	Year         *string `json:"year"`
	Limit        *int    `json:"limit"`
	Page         *int    `json:"page"`
	UpdatedAfter *int64  `json:"updated_after"`
}

// AddParticipantsRequest Struct used for the request to add/update participants for an event.
type AddParticipantsRequest struct {
	Slug         string        `json:"slug"`
	Year         string        `json:"year"`
	Participants []Participant `json:"participants"`
	UpdatedAfter *int64        `json:"updated_after"`
}

// AddParticipantRequest Struct used for the request to add/update participants for an event.
type AddParticipantRequest struct {
	Slug         string      `json:"slug"`
	Year         string      `json:"year"`
	Participant  Participant `json:"participant"`
	UpdatedAfter *int64      `json:"updated_after"`
}

// DeleteParticipantsRequest Struct used for the request to delete participants for an event.
type DeleteParticipantsRequest struct {
	Slug        string   `json:"slug"`
	Year        string   `json:"year"`
	Identifiers []string `json:"identifiers"`
}

