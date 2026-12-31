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
	"unicode/utf8"

	"github.com/labstack/echo/v5"
)

// maxAlternateIdLength is how long the participant table lets an alternate id be.
const maxAlternateIdLength = 100

// copyAlternateId makes the id for a second entry of someone, saved with a new bib. It's the same
// each time for the same person and bib, so sending a request again doesn't add another copy.
func copyAlternateId(alternateId string, bib string) string {
	output := fmt.Sprintf("%s-bib-%s", alternateId, strings.TrimSpace(bib))
	if len(output) > maxAlternateIdLength {
		output = output[len(output)-maxAlternateIdLength:]
		// the cut can land in the middle of a letter such as é, which the database won't save the rest of
		for len(output) > 0 && !utf8.RuneStart(output[0]) {
			output = output[1:]
		}
	}
	return output
}

// newAlternateId makes an id for someone added without one. The name keeps it readable and the suffix keeps it
// unique, so the name is cut short when the two together are longer than the participant table allows.
func newAlternateId(first string, last string, suffix string) string {
	name := []rune(first + last)
	if room := maxAlternateIdLength - len("new") - len(suffix); len(string(name)) > room {
		for len(string(name)) > room {
			name = name[:len(name)-1]
		}
	}
	return "new" + string(name) + suffix
}

// sameBib compares bibs ignoring case and spaces. An empty bib is never the same as another.
func sameBib(one string, two string) bool {
	one = strings.TrimSpace(one)
	two = strings.TrimSpace(two)
	return len(one) > 0 && strings.EqualFold(one, two)
}

// checkBibs gets participants from a request ready to save. A bib someone else already has is
// still saved, since a device with poor service may not have heard about the other person yet,
// but the later entry is marked as a duplicate and a warning says who else has it. Two people
// swapping bibs in the same request isn't a conflict.
//
// With makeCopies set (the add routes), someone already saved who's sent with a different bib
// keeps their bib and a second entry, with its own id and the new bib, is saved for them and
// marked as a duplicate. If they had no bib, they're given the new one instead.
//
// Returns the participants to save, which of them need their bib set afterward because adding
// someone already saved doesn't change their bib, and the warnings for the user.
func checkBibs(eventYearID int64, participants []types.Participant, makeCopies bool) ([]types.Participant, []types.Participant, []string, error) {
	output := make([]types.Participant, 0)
	setBibs := make([]types.Participant, 0)
	warnings := make([]string, 0)
	existing, err := database.GetParticipants(eventYearID, 0, 0, nil)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("error retrieving participants: %v", err)
	}
	saved := make(map[string]types.Participant)
	for _, part := range existing {
		saved[part.AlternateId] = part
	}
	copies := make(map[string]bool)
	needsBib := make(map[string]bool)
	for _, part := range participants {
		old, found := saved[part.AlternateId]
		if makeCopies && found && len(strings.TrimSpace(part.Bib)) > 0 && !sameBib(old.Bib, part.Bib) {
			if len(strings.TrimSpace(old.Bib)) < 1 {
				needsBib[part.AlternateId] = true
				output = append(output, part)
				continue
			}
			original := part
			original.Bib = old.Bib
			output = append(output, original)
			second := part
			second.AlternateId = copyAlternateId(part.AlternateId, part.Bib)
			second.Duplicate = true
			copies[second.AlternateId] = true
			output = append(output, second)
			warnings = append(warnings, fmt.Sprintf(
				"%s %s already has bib %s, so a second entry was saved for them with bib %s.",
				part.First,
				part.Last,
				strings.TrimSpace(old.Bib),
				strings.TrimSpace(part.Bib),
			))
			continue
		}
		output = append(output, part)
	}
	// anyone saved who isn't in this request keeps their bib
	inRequest := make(map[string]bool)
	for _, part := range output {
		inRequest[part.AlternateId] = true
	}
	others := make([]types.Participant, 0)
	for _, part := range existing {
		if !inRequest[part.AlternateId] {
			others = append(others, part)
		}
	}
	// An entry is the later one if someone not in the request, or earlier in it, has its bib.
	for i := range output {
		var other *types.Participant = nil
		for j := range others {
			if sameBib(others[j].Bib, output[i].Bib) {
				other = &others[j]
				break
			}
		}
		for j := 0; j < i && other == nil; j++ {
			if output[j].AlternateId != output[i].AlternateId && sameBib(output[j].Bib, output[i].Bib) {
				other = &output[j]
			}
		}
		if other != nil {
			output[i].Duplicate = true
			warnings = append(warnings, bibTakenMessage(output[i].Bib, other))
		} else if !copies[output[i].AlternateId] {
			output[i].Duplicate = false
		}
		if needsBib[output[i].AlternateId] {
			setBibs = append(setBibs, output[i])
		}
	}
	return output, setBibs, warnings, nil
}

// bibTakenMessage tells the user who else has a bib.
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
	linked, err := database.GetLinkedAccounts(multi.Account.Identifier)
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
	linked, err := database.GetLinkedAccounts(multi.Account.Identifier)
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
	if msg := shortenMobiles(partToAdd); len(msg) > 0 {
		return getAPIError(c, http.StatusBadRequest, msg, nil)
	}
	// create a unique alternate id if none is set, two people with the same name
	// would otherwise overwrite each other
	if len(partToAdd[0].AlternateId) < 1 {
		partToAdd[0].AlternateId = newAlternateId(partToAdd[0].First, partToAdd[0].Last, fmt.Sprintf("%d", time.Now().UnixNano()))
	}
	partToAdd[0].UpdatedAt = time.Now().UTC().Unix()
	// mark the entry if someone else has the bib, or save a second entry for a new bib
	toSave, setBibs, warnings, err := checkBibs(multi.EventYear.Identifier, partToAdd, true)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Checking Bib", err)
	}
	participants, err := database.AddParticipants(multi.EventYear.Identifier, toSave)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Adding Participants", err)
	}
	if len(setBibs) > 0 {
		_, err = database.UpdateParticipants(multi.EventYear.Identifier, setBibs)
		if err != nil {
			return getAPIError(c, http.StatusInternalServerError, "Error Adding Participants", err)
		}
	}
	if len(participants) < 1 {
		return getAPIError(c, http.StatusInternalServerError, "Unexpected Number of Participants Added", nil)
	}
	updated := make([]types.Participant, 0)
	if request.UpdatedAfter != nil && *request.UpdatedAfter >= 0 {
		updated, err = database.GetParticipants(multi.EventYear.Identifier, 0, 0, request.UpdatedAfter)
		if err != nil {
			return getAPIError(c, http.StatusInternalServerError, "Error Fetching Updated Participants", err)
		}
	}
	// the entry with the bib that was sent is the second one if a copy was made
	return c.JSON(http.StatusOK, types.UpdateParticipantResponse{
		Participant: participants[len(participants)-1],
		Updated:     updated,
		Warnings:    warnings,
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
	linked, err := database.GetLinkedAccounts(multi.Account.Identifier)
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
	if !request.Participant.ShortenMobile() {
		return getAPIError(c, http.StatusBadRequest, "Phone Number Too Long", nil)
	}
	// set the updated at field on the participant
	request.Participant.UpdatedAt = time.Now().UTC().Unix()
	// mark them if someone else has the bib
	toSave, _, warnings, err := checkBibs(multi.EventYear.Identifier, []types.Participant{request.Participant}, false)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Checking Bib", err)
	}
	part, err := database.UpdateParticipant(multi.EventYear.Identifier, toSave[0])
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
		Warnings:    warnings,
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
	linked, err := database.GetLinkedAccounts(multi.Account.Identifier)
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
	if msg := shortenMobiles(partsToAdd); len(msg) > 0 {
		return getAPIError(c, http.StatusBadRequest, msg, nil)
	}
	// mark anyone given a bib someone else has
	partsToAdd, _, warnings, err := checkBibs(multi.EventYear.Identifier, partsToAdd, false)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Checking Bibs", err)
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
		Warnings:     warnings,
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
	linked, err := database.GetLinkedAccounts(multi.Account.Identifier)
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
			// two people with the same name would otherwise overwrite each other, and the index
			// keeps two added in the same instant apart
			if len(part.AlternateId) < 1 || part.AlternateId == "-1" || part.AlternateId == "0" {
				part.AlternateId = newAlternateId(part.First, part.Last, fmt.Sprintf("%d-%d", time.Now().UnixNano(), len(partsToAdd)))
			}
			part.UpdatedAt = updatedAt
			partsToAdd = append(partsToAdd, part)
		}
	}
	if len(partsToAdd) < 1 {
		return getAPIError(c, http.StatusBadRequest, "Invalid", nil)
	}
	if msg := shortenMobiles(partsToAdd); len(msg) > 0 {
		return getAPIError(c, http.StatusBadRequest, msg, nil)
	}
	// mark anyone given a bib someone else has, and save second entries for new bibs
	partsToAdd, setBibs, warnings, err := checkBibs(multi.EventYear.Identifier, partsToAdd, true)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Checking Bibs", err)
	}
	participants, err := database.AddParticipants(multi.EventYear.Identifier, partsToAdd)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Adding Participants", err)
	}
	if len(setBibs) > 0 {
		_, err = database.UpdateParticipants(multi.EventYear.Identifier, setBibs)
		if err != nil {
			return getAPIError(c, http.StatusInternalServerError, "Error Adding Participants", err)
		}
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
		Warnings:     warnings,
	})
}

