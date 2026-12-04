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
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
)

// findBibConflict looks for another participant in the event year already using the given bib.
// alternateId is the id of the participant being saved so it isn't counted against itself.
// Returns the participant using the bib, or nil if the bib is free.
func findBibConflict(eventYearID int64, bib string, alternateId string) (*types.Participant, error) {
	var output *types.Participant = nil
	bib = strings.TrimSpace(bib)
	if len(bib) < 1 {
		return output, nil
	}
	participants, err := database.GetParticipants(eventYearID, 0, 0, nil)
	if err != nil {
		return nil, fmt.Errorf("error retrieving participants: %v", err)
	}
	for i := range participants {
		if participants[i].AlternateId != alternateId && strings.EqualFold(strings.TrimSpace(participants[i].Bib), bib) {
			output = &participants[i]
			break
		}
	}
	return output, nil
}

// bibTakenMessage tells the user who already has a bib.
func bibTakenMessage(bib string, other *types.Participant) string {
	return fmt.Sprintf("Bib %s is already assigned to %s %s.", strings.TrimSpace(bib), other.First, other.Last)
}

func (h Handler) RGetParticipants(c *echo.Context) error {
	var request types.GetParticipantsRequest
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
	if account.Locked {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("account locked"))
	}
	year := ""
	if request.Year != nil {
		year = *request.Year
	}
	if len(request.Slug) < 1 {
		return getAPIError(c, http.StatusBadRequest, "Bad Request", errors.New("no slug/year specified"))
	}
	multi, err := database.GetAccountEventAndYear(request.Slug, year)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Event/Year", nil)
	}
	if multi == nil || multi.Event == nil || multi.EventYear == nil {
		return getAPIError(c, http.StatusNotFound, "Event/Year Not Found", nil)
	}
	linked, err := database.GetLinkedAccounts(multi.Account.Email)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Linked Accounts", nil)
	}
	is_linked := false
	for _, acc := range linked {
		if acc.Identifier == account.Identifier {
			is_linked = true
			break
		}
	}
	// Verify they're allowed to pull these identifiers
	if account.Type != "admin" && account.Identifier != multi.Event.AccountIdentifier && !is_linked {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("ownership error"))
	}
	limit := getLimit(request.Limit)
	page := getPage(request.Page)
	participants, err := database.GetParticipants(multi.EventYear.Identifier, limit, page, request.UpdatedAfter)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Participants", err)
	}
	return c.JSON(http.StatusOK, types.GetParticipantsResponse{
		Event:        *multi.Event,
		Year:         *multi.EventYear,
		Participants: participants,
	})
}

func (h Handler) RAddParticipant(c *echo.Context) error {
	var request types.AddParticipantRequest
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
	if account.Locked {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("account locked"))
	}
	if len(request.Slug) < 1 || len(request.Year) < 1 {
		return getAPIError(c, http.StatusBadRequest, "Bad Request", errors.New("no slug/year specified"))
	}
	multi, err := database.GetAccountEventAndYear(request.Slug, request.Year)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Event/Year", nil)
	}
	if multi == nil || multi.Event == nil || multi.EventYear == nil {
		return getAPIError(c, http.StatusNotFound, "Event/Year Not Found", nil)
	}
	linked, err := database.GetLinkedAccounts(multi.Account.Email)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Linked Accounts", nil)
	}
	is_linked := false
	for _, acc := range linked {
		if acc.Identifier == account.Identifier {
			is_linked = true
			break
		}
	}
	// Verify they're allowed to pull these identifiers
	if account.Type != "admin" && account.Identifier != multi.Event.AccountIdentifier && !is_linked {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("ownership error"))
	}
	// validate participants
	var partToAdd []types.Participant
	// Validate, only add if it passes validation.
	if err := request.Participant.Validate(h.validate); err == nil {
		partToAdd = append(partToAdd, request.Participant)
	}
	if len(partToAdd) < 1 {
		return getAPIError(c, http.StatusBadRequest, "Invalid", nil)
	}
	// create a unique alternate id if none is set, two people with the same name
	// would otherwise overwrite each other
	if len(partToAdd[0].AlternateId) < 1 {
		partToAdd[0].AlternateId = fmt.Sprintf("new%s%s%d", partToAdd[0].First, partToAdd[0].Last, time.Now().UnixNano())
	}
	// make sure nobody else already has this bib
	other, err := findBibConflict(multi.EventYear.Identifier, partToAdd[0].Bib, partToAdd[0].AlternateId)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Checking Bib", err)
	}
	if other != nil {
		return getAPIError(c, http.StatusConflict, bibTakenMessage(partToAdd[0].Bib, other), nil)
	}
	partToAdd[0].UpdatedAt = time.Now().UTC().Unix()
	participants, err := database.AddParticipants(multi.EventYear.Identifier, partToAdd)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Adding Participants", err)
	}
	if len(participants) != 1 {
		return getAPIError(c, http.StatusInternalServerError, "Unexpected Number of Participants Added", nil)
	}
	updated := make([]types.Participant, 0)
	if request.UpdatedAfter != nil && *request.UpdatedAfter >= 0 {
		updated, err = database.GetParticipants(multi.EventYear.Identifier, 0, 0, request.UpdatedAfter)
		if err != nil {
			return getAPIError(c, http.StatusInternalServerError, "Error Fetching Updated Participants", err)
		}
	}
	return c.JSON(http.StatusOK, types.UpdateParticipantResponse{
		Participant: participants[0],
		Updated:     updated,
	})
}

func (h Handler) RDeleteParticipants(c *echo.Context) error {
	var request types.DeleteParticipantsRequest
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
	if account.Locked {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("account locked"))
	}
	if len(request.Slug) < 1 || len(request.Year) < 1 {
		return getAPIError(c, http.StatusBadRequest, "Bad Request", errors.New("no slug/year specified"))
	}
	multi, err := database.GetAccountEventAndYear(request.Slug, request.Year)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Event/Year", nil)
	}
	if multi == nil || multi.Event == nil || multi.EventYear == nil {
		return getAPIError(c, http.StatusNotFound, "Event/Year Not Found", nil)
	}
	// Verify they're allowed to pull these identifiers
	if account.Type != "admin" && account.Identifier != multi.Event.AccountIdentifier {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("ownership error"))
	}
	count, err := database.DeleteParticipants(multi.EventYear.Identifier, request.Identifiers)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Deleting Participants", err)
	}
	return c.JSON(http.StatusOK, types.AddResultsResponse{
		Count: int(count),
	})
}

func (h Handler) RUpdateParticipant(c *echo.Context) error {
	var request types.UpdateParticipantRequest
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
	if account.Locked {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("account locked"))
	}
	if len(request.Slug) < 1 || len(request.Year) < 1 {
		return getAPIError(c, http.StatusBadRequest, "Bad Request", errors.New("no slug/year specified"))
	}
	multi, err := database.GetAccountEventAndYear(request.Slug, request.Year)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Event/Year", nil)
	}
	if multi == nil || multi.Event == nil || multi.EventYear == nil {
		return getAPIError(c, http.StatusNotFound, "Event/Year Not Found", nil)
	}
	linked, err := database.GetLinkedAccounts(multi.Account.Email)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Linked Accounts", nil)
	}
	is_linked := false
	for _, acc := range linked {
		if acc.Identifier == account.Identifier {
			is_linked = true
			break
		}
	}
	// Verify they're allowed to pull these identifiers
	if account.Type != "admin" && account.Identifier != multi.Event.AccountIdentifier && !is_linked {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("ownership error"))
	}
	if err := request.Participant.Validate(h.validate); err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Participant", err)
	}
	// make sure nobody else already has this bib
	other, err := findBibConflict(multi.EventYear.Identifier, request.Participant.Bib, request.Participant.AlternateId)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Checking Bib", err)
	}
	if other != nil {
		return getAPIError(c, http.StatusConflict, bibTakenMessage(request.Participant.Bib, other), nil)
	}
	// set the updated at field on the participant
	request.Participant.UpdatedAt = time.Now().UTC().Unix()
	part, err := database.UpdateParticipant(multi.EventYear.Identifier, request.Participant)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Updating Participant", err)
	}
	updated := make([]types.Participant, 0)
	if request.UpdatedAfter != nil && *request.UpdatedAfter >= 0 {
		updated, err = database.GetParticipants(multi.EventYear.Identifier, 0, 0, request.UpdatedAfter)
		if err != nil {
			return getAPIError(c, http.StatusInternalServerError, "Error Fetching Updated Participants", err)
		}
	}
	return c.JSON(http.StatusOK, types.UpdateParticipantResponse{
		Participant: *part,
		Updated:     updated,
	})
}

func (h Handler) RUpdateManyParticipants(c *echo.Context) error {
	var request types.AddParticipantsRequest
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
	if account.Locked {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("account locked"))
	}
	if len(request.Slug) < 1 || len(request.Year) < 1 {
		return getAPIError(c, http.StatusBadRequest, "Bad Request", errors.New("no slug/year specified"))
	}
	multi, err := database.GetAccountEventAndYear(request.Slug, request.Year)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Event/Year", nil)
	}
	if multi == nil || multi.Event == nil || multi.EventYear == nil {
		return getAPIError(c, http.StatusNotFound, "Event/Year Not Found", nil)
	}
	linked, err := database.GetLinkedAccounts(multi.Account.Email)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Linked Accounts", nil)
	}
	is_linked := false
	for _, acc := range linked {
		if acc.Identifier == account.Identifier {
			is_linked = true
			break
		}
	}
	// Verify they're allowed to pull these identifiers
	if account.Type != "admin" && account.Identifier != multi.Event.AccountIdentifier && !is_linked {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("ownership error"))
	}
	// validate participants
	var partsToAdd []types.Participant
	// Validate, only add if it passes validation.
	updatedAt := time.Now().UTC().Unix()
	for _, part := range request.Participants {
		if err := part.Validate(h.validate); err == nil {
			part.UpdatedAt = updatedAt // update the value for UpdatedAt
			partsToAdd = append(partsToAdd, part)
		}
	}
	if len(partsToAdd) < 1 {
		return getAPIError(c, http.StatusBadRequest, "No Valid Participants", nil)
	}
	participants, err := database.UpdateParticipants(multi.EventYear.Identifier, partsToAdd)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Adding Participants", err)
	}
	updated := make([]types.Participant, 0)
	if request.UpdatedAfter != nil && *request.UpdatedAfter >= 0 {
		updated, err = database.GetParticipants(multi.EventYear.Identifier, 0, 0, request.UpdatedAfter)
		if err != nil {
			return getAPIError(c, http.StatusInternalServerError, "Error Fetching Updated Participants", err)
		}
	}
	return c.JSON(http.StatusOK, types.UpdateParticipantsResponse{
		Participants: participants,
		Updated:      updated,
	})
}

func (h Handler) RAddManyParticipants(c *echo.Context) error {
	var request types.AddParticipantsRequest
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
	if account.Locked {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("account locked"))
	}
	if len(request.Slug) < 1 || len(request.Year) < 1 {
		return getAPIError(c, http.StatusBadRequest, "Bad Request", errors.New("no slug/year specified"))
	}
	multi, err := database.GetAccountEventAndYear(request.Slug, request.Year)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Event/Year", nil)
	}
	if multi == nil || multi.Event == nil || multi.EventYear == nil {
		return getAPIError(c, http.StatusNotFound, "Event/Year Not Found", nil)
	}
	linked, err := database.GetLinkedAccounts(multi.Account.Email)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Linked Accounts", nil)
	}
	is_linked := false
	for _, acc := range linked {
		if acc.Identifier == account.Identifier {
			is_linked = true
			break
		}
	}
	// Verify they're allowed to pull these identifiers
	if account.Type != "admin" && account.Identifier != multi.Event.AccountIdentifier && !is_linked {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("ownership error"))
	}
	// validate participants
	var partsToAdd []types.Participant
	// Validate, only add if it passes validation.
	updatedAt := time.Now().UTC().Unix()
	for _, part := range request.Participants {
		if err := part.Validate(h.validate); err == nil {
			// create random alternate id if none is set
			if len(part.AlternateId) < 1 || part.AlternateId == "-1" || part.AlternateId == "0" {
				part.AlternateId = fmt.Sprintf("new%s%s", part.First, part.Last)
			}
			part.UpdatedAt = updatedAt
			partsToAdd = append(partsToAdd, part)
		}
	}
	if len(partsToAdd) < 1 {
		return getAPIError(c, http.StatusBadRequest, "Invalid", nil)
	}
	participants, err := database.AddParticipants(multi.EventYear.Identifier, partsToAdd)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Adding Participants", err)
	}
	updated := make([]types.Participant, 0)
	if request.UpdatedAfter != nil && *request.UpdatedAfter >= 0 {
		updated, err = database.GetParticipants(multi.EventYear.Identifier, 0, 0, request.UpdatedAfter)
		if err != nil {
			return getAPIError(c, http.StatusInternalServerError, "Error Fetching Updated Participants", err)
		}
	}
	return c.JSON(http.StatusOK, types.UpdateParticipantsResponse{
		Participants: participants,
		Updated:      updated,
	})
}

