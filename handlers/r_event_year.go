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

	"github.com/labstack/echo/v5"
)

func (h Handler) RGetEventYears(c *echo.Context) error {
	var request types.GetEventYearRequest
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
	if len(request.Slug) < 1 {
		return getAPIError(c, http.StatusBadRequest, "Bad Request", errors.New("no slug specified"))
	}
	event, err := database.GetEvent(request.Slug)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Event", nil)
	}
	if event == nil {
		return getAPIError(c, http.StatusNotFound, "Event Not Found", nil)
	}
	// Verify they're allowed to pull these identifiers
	if account.Type != "admin" && account.Identifier != event.AccountIdentifier {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("ownership error"))
	}
	eventYears, err := database.GetEventYears(request.Slug)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Event Years", nil)
	}
	return c.JSON(http.StatusOK, types.EventYearsResponse{
		EventYears: eventYears,
	})
}

func (h Handler) RGetAllEventYears(c *echo.Context) error {
	// Get Key from Authorization Header
	account, err := verifyToken(c.Request())
	if err != nil {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized Token", err)
	}
	if account == nil {
		return getAPIError(c, http.StatusNotFound, "Account Not Found", nil)
	}
	events, err := database.GetAllEvents()
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Event Years", err)
	}
	eventDict := make(map[int64]types.Event)
	for _, event := range events {
		eventDict[event.Identifier] = event
	}
	years, err := database.GetAllEventYears()
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Event Years", err)
	}
	// Only the account owner can access restricted events.
	output := make([]types.AllEventYear, 0)
	for _, year := range years {
		ev, ok := eventDict[year.EventIdentifier]
		if ok {
			if !ev.AccessRestricted || account.Identifier == ev.AccountIdentifier {
				output = append(output, types.AllEventYear{
					Name:        ev.Name,
					Slug:        ev.Slug,
					Year:        year.Year,
					DateTime:    year.DateTime,
					DaysAllowed: year.DaysAllowed,
					RankingType: year.RankingType,
					TimeZone:    year.TimeZone,
				})
			}
		}
	}
	return c.JSON(http.StatusOK, types.AllEventYearsResponse{
		EventYears: output,
	})
}

func (h Handler) RAddEventYear(c *echo.Context) error {
	var request types.ModifyEventYearRequest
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
	// validate information we're adding
	err = request.EventYear.Validate(h.validate)
	if err != nil {
		return getAPIError(c, http.StatusBadRequest, "Validation Error", err)
	}
	event, err := database.GetEvent(request.Slug)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Event", err)
	}
	if event == nil {
		return getAPIError(c, http.StatusNotFound, "Event Not Found", nil)
	}
	// Verify they're allowed to add this event.
	if account.Identifier != event.AccountIdentifier && account.Type != "admin" {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("ownership error"))
	}
	eventYear, err := database.AddEventYear(types.EventYear{
		EventIdentifier: event.Identifier,
		Year:            request.EventYear.Year,
		DateTime:        request.EventYear.GetDateTime(),
		DaysAllowed:     request.EventYear.DaysAllowed,
		RankingType:     request.EventYear.RankingType,
		TimeZone:        request.EventYear.GetTimeZone(""),
	})
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Adding Event Year (Duplicate Year Likely)", err)
	}
	return c.JSON(http.StatusOK, types.EventYearResponse{
		Event:     *event,
		EventYear: *eventYear,
	})
}

func (h Handler) RUpdateEventYear(c *echo.Context) error {
	var request types.ModifyEventYearRequest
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
	// validate information we're adding
	err = request.EventYear.Validate(h.validate)
	if err != nil {
		return getAPIError(c, http.StatusBadRequest, "Validation Error", err)
	}
	mult, err := database.GetEventAndYear(request.Slug, request.EventYear.Year)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Event/Year", err)
	}
	if mult == nil || mult.Event == nil || mult.EventYear == nil {
		return getAPIError(c, http.StatusNotFound, "Event/Year Not Found", nil)
	}
	// Verify they're allowed to modify this event year.
	if account.Identifier != mult.Event.AccountIdentifier && account.Type != "admin" {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("ownership error"))
	}
	err = database.UpdateEventYear(types.EventYear{
		EventIdentifier: mult.EventYear.EventIdentifier,
		Identifier:      mult.EventYear.Identifier,
		Year:            mult.EventYear.Year,
		DateTime:        request.EventYear.GetDateTime(),
		DaysAllowed:     request.EventYear.DaysAllowed,
		RankingType:     request.EventYear.RankingType,
		TimeZone:        request.EventYear.GetTimeZone(mult.EventYear.TimeZone),
	})
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Updating Event", err)
	}
	eventYear, err := database.GetEventYear(request.Slug, request.EventYear.Year)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Event Year", err)
	}
	return c.JSON(http.StatusOK, types.EventYearResponse{
		Event:     *mult.Event,
		EventYear: *eventYear,
	})
}

func (h Handler) RDeleteEventYear(c *echo.Context) error {
	var request types.DeleteEventYearRequest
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
	if len(request.Slug) < 1 || len(request.Year) < 1 {
		return getAPIError(c, http.StatusBadRequest, "Bad Request", errors.New("no slug/year specified"))
	}
	mult, err := database.GetEventAndYear(request.Slug, request.Year)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Event/Year", err)
	}
	if mult == nil || mult.Event == nil || mult.EventYear == nil {
		return getAPIError(c, http.StatusNotFound, "Event/Year Not Found", nil)
	}
	// Verify they're allowed to modify this event year.
	if account.Identifier != mult.Event.AccountIdentifier && account.Type != "admin" {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("ownership error"))
	}
	err = database.DeleteEventYear(*mult.EventYear)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Deleting Event Year", err)
	}
	return c.NoContent(http.StatusOK)
}

