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
	"errors"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
)

// RGetEvents Used with a JWT for the website to get an account events.
func (h Handler) RGetEvents(c *echo.Context) error {
	var request types.GetREventsRequest
	if err := c.Bind(&request); err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Request Body", err)
	}
	account, err := verifyToken(c.Request())
	if err != nil {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized Token", err)
	}
	if account == nil {
		return getAPIError(c, http.StatusNotFound, "Account Not Found", nil)
	}
	// If the user is not an admin and they're requesting events for another account deny them.
	if account.Type != "admin" && request.Email != nil && !strings.EqualFold(account.Email, *request.Email) {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("ownership error"))
	}
	// We're either pulling account events for the calling account, or the requesting email
	if request.Email != nil {
		// The accounts API says who has the email, not a row here that might still have it.
		account, err = findAccount(*request.Email)
		if err != nil {
			return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Account", err)
		}
		// An email nobody has has no events.
		if account == nil {
			return c.JSON(http.StatusOK, types.GetEventsResponse{
				Events: []types.Event{},
			})
		}
	}
	events, err := database.GetAccountEvents(account.Identifier)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Events", nil)
	}
	return c.JSON(http.StatusOK, types.GetEventsResponse{
		Events: events,
	})
}

// RGetEventsWithYears Used with a JWT for the website to get an account's events, each with every
// one of its years, so the website can list every year of every event. Admins can ask for another
// account's by email, as with RGetEvents.
func (h Handler) RGetEventsWithYears(c *echo.Context) error {
	var request types.GetREventsRequest
	if err := c.Bind(&request); err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Request Body", err)
	}
	account, err := verifyToken(c.Request())
	if err != nil {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized Token", err)
	}
	if account == nil {
		return getAPIError(c, http.StatusNotFound, "Account Not Found", nil)
	}
	if account.Type != "admin" && request.Email != nil && !strings.EqualFold(account.Email, *request.Email) {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("ownership error"))
	}
	output := make([]types.EventWithYears, 0)
	if request.Email != nil {
		account, err = findAccount(*request.Email)
		if err != nil {
			return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Account", err)
		}
		// An email nobody has has no events.
		if account == nil {
			return c.JSON(http.StatusOK, types.GetEventsWithYearsResponse{
				Events: output,
			})
		}
	}
	events, err := database.GetAccountEvents(account.Identifier)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Events", err)
	}
	// every year at once, rather than asking for each event's
	years, err := database.GetAllEventYears()
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Event Years", err)
	}
	eventYears := make(map[int64][]types.EventYear)
	for _, year := range years {
		eventYears[year.EventIdentifier] = append(eventYears[year.EventIdentifier], year)
	}
	for _, event := range events {
		found := eventYears[event.Identifier]
		if found == nil {
			found = make([]types.EventYear, 0)
		}
		output = append(output, types.EventWithYears{
			Event: event,
			Years: found,
		})
	}
	return c.JSON(http.StatusOK, types.GetEventsWithYearsResponse{
		Events: output,
	})
}

// RAddEvent Used with a JWT for the website to add an event.
func (h Handler) RAddEvent(c *echo.Context) error {
	var request types.AddEventRequest
	if err := c.Bind(&request); err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Request Body", err)
	}
	account, err := verifyToken(c.Request())
	if err != nil {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized Token", err)
	}
	if account == nil {
		return getAPIError(c, http.StatusNotFound, "Account Not Found", nil)
	}
	// Registration accounts only work with participants.
	if account.Type == "registration" {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("registration accounts cannot change events"))
	}
	// Validate the Event
	if err := request.Event.Validate(h.validate); err != nil {
		return getAPIError(c, http.StatusBadRequest, "Validation Error", err)
	}
	// Verify that the user has access to add an event if the email is set.
	if request.Email != nil && !strings.EqualFold(*request.Email, account.Email) && account.Type != "admin" {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("ownership error"))
	}
	id := account.Identifier
	if request.Email != nil {
		a, err := findAccount(*request.Email)
		if err != nil {
			return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Account", err)
		}
		if a == nil {
			return getAPIError(c, http.StatusNotFound, "Account Not Found", nil)
		}
		if a.Type == "registration" {
			return getAPIError(c, http.StatusBadRequest, "Registration Accounts Cannot Own Events", nil)
		}
		id = a.Identifier
	}
	event, err := database.AddEvent(types.Event{
		AccountIdentifier: id,
		Name:              request.Event.Name,
		CertificateName:   request.Event.CertificateName,
		Slug:              request.Event.Slug,
		Website:           request.Event.Website,
		Image:             request.Event.Image,
		ContactEmail:      request.Event.ContactEmail,
		AccessRestricted:  request.Event.AccessRestricted,
		Type:              request.Event.Type,
	})
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Adding Event (Duplicate Slug/Name Likely)", err)
	}
	return c.JSON(http.StatusOK, types.ModifyEventResponse{
		Event: *event,
	})
}

// RUpdateEvent Used with a JWT for the website to update an event.
func (h Handler) RUpdateEvent(c *echo.Context) error {
	var request types.UpdateEventRequest
	if err := c.Bind(&request); err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Request Body", err)
	}
	account, err := verifyToken(c.Request())
	if err != nil {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized Token", err)
	}
	if account == nil {
		return getAPIError(c, http.StatusNotFound, "Account Not Found", nil)
	}
	// Registration accounts only work with participants.
	if account.Type == "registration" {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("registration accounts cannot change events"))
	}
	// Validate the Event
	if err := request.Event.Validate(h.validate); err != nil {
		return getAPIError(c, http.StatusBadRequest, "Validation Error", err)
	}
	event, err := database.GetEvent(request.Event.Slug)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Event", err)
	}
	if event == nil {
		return getAPIError(c, http.StatusNotFound, "Event Not Found", nil)
	}
	// Verify that the user has access to update the event.
	if event.AccountIdentifier != account.Identifier && account.Type != "admin" {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("ownership error"))
	}
	err = database.UpdateEvent(types.Event{
		Identifier:       event.Identifier,
		Name:             request.Event.Name,
		CertificateName:  request.Event.CertificateName,
		Slug:             request.Event.Slug,
		ContactEmail:     request.Event.ContactEmail,
		Website:          request.Event.Website,
		Image:            request.Event.Image,
		AccessRestricted: request.Event.AccessRestricted,
		Type:             request.Event.Type,
	})
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Updating Event (Nothing to Update / Name Conflict)", err)
	}
	event, err = database.GetEvent(request.Event.Slug)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Event", err)
	}
	return c.JSON(http.StatusOK, types.ModifyEventResponse{
		Event: *event,
	})
}

// RDeleteEvent Used with a JWT for the website to delete an event.
func (h Handler) RDeleteEvent(c *echo.Context) error {
	var request types.DeleteEventRequest
	if err := c.Bind(&request); err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Request Body", err)
	}
	account, err := verifyToken(c.Request())
	if err != nil {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized Token", err)
	}
	if account == nil {
		return getAPIError(c, http.StatusNotFound, "Account Not Found", nil)
	}
	// Registration accounts only work with participants.
	if account.Type == "registration" {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("registration accounts cannot change events"))
	}
	if len(request.Slug) < 1 {
		return getAPIError(c, http.StatusBadRequest, "Bad Request", errors.New("no slug provided"))
	}
	event, err := database.GetEvent(request.Slug)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Event", err)
	}
	if event == nil {
		return getAPIError(c, http.StatusNotFound, "Event Not Found", nil)
	}
	// Verify that the user has access to delete the event.
	if event.AccountIdentifier != account.Identifier && account.Type != "admin" {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("ownership error"))
	}
	err = database.DeleteEvent(*event)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Deleting Event", err)
	}
	return c.NoContent(http.StatusOK)
}

