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

func (h Handler) AddBannedPhone(c *echo.Context) error {
	if c.Request().Method != http.MethodPost {
		return getAPIError(c, http.StatusBadRequest, "Invalid Method", nil)
	}
	// No need for keys for any of these calls
	var request types.ModifyBannedPhoneRequest
	if err := c.Bind(&request); err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Request Body", err)
	}
	phone, ok := canonicalPhone(request.Phone)
	if !ok {
		return getAPIError(c, http.StatusBadRequest, "Invalid Phone Field", nil)
	}
	err := database.AddBlockedPhone(phone)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Adding Phone", err)
	}
	return c.NoContent(http.StatusOK)
}

// requireWriteKey checks that the request has a valid, unexpired write or delete key. The blocked
// lists are every email address and phone number that has asked not to be contacted, so read keys,
// which are built into public pages like the results website, can't get them.
// It returns false after sending the error response.
func requireWriteKey(c *echo.Context) (bool, error) {
	k, err := retrieveKey(c.Request())
	if err != nil || k == nil {
		return false, getAPIError(c, http.StatusUnauthorized, "Error Getting Key From Authorization Header", err)
	}
	mkey, err := database.GetKeyAndAccount(*k)
	if err != nil {
		return false, getAPIError(c, http.StatusInternalServerError, "Error Retrieving Key/Account", err)
	}
	if mkey == nil || mkey.Key == nil || mkey.Account == nil {
		return false, getAPIError(c, http.StatusUnauthorized, "Key/Account Not Found", nil)
	}
	if mkey.Key.Expired() {
		return false, getAPIError(c, http.StatusUnauthorized, "Expired Key", nil)
	}
	if !mkey.Key.IsAllowed(c.Request().Referer()) {
		return false, getAPIError(c, http.StatusUnauthorized, "Host Not Allowed", nil)
	}
	if mkey.Key.Type != "write" && mkey.Key.Type != "delete" {
		return false, getAPIError(c, http.StatusUnauthorized, "Key Not Allowed", errors.New("read key not allowed to get blocked list"))
	}
	return true, nil
}

func (h Handler) GetBannedPhones(c *echo.Context) error {
	if c.Request().Method != http.MethodGet {
		return getAPIError(c, http.StatusBadRequest, "Invalid Method", nil)
	}
	if ok, err := requireWriteKey(c); !ok {
		return err
	}
	phones, err := database.GetBlockedPhones()
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Fetching Blocked Phones", err)
	}
	return c.JSON(http.StatusOK, types.GetBannedPhonesResponse{
		Phones: phones,
	})
}

func (h Handler) RemoveBannedPhone(c *echo.Context) error {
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
	if account.Type != "admin" {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("not admin"))
	}
	if c.Request().Method != http.MethodPost {
		return getAPIError(c, http.StatusBadRequest, "Invalid Method", nil)
	}
	var request types.ModifyBannedPhoneRequest
	if err := c.Bind(&request); err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Request Body", err)
	}
	phone, ok := canonicalPhone(request.Phone)
	if !ok {
		return getAPIError(c, http.StatusBadRequest, "Invalid Phone Field", nil)
	}
	// Remove every format the number may have been stored in.
	for _, variant := range phoneVariants(phone) {
		if err = database.UnblockPhone(variant); err != nil {
			return getAPIError(c, http.StatusInternalServerError, "Error Unblocking Phone", err)
		}
	}
	return c.NoContent(http.StatusOK)
}

func (h Handler) AddBannedEmail(c *echo.Context) error {
	if c.Request().Method != http.MethodPost {
		return getAPIError(c, http.StatusBadRequest, "Invalid Method", nil)
	}
	// No need for keys for any of these calls
	var request types.ModifyBannedEmailRequest
	if err := c.Bind(&request); err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Request Body", err)
	}
	err := h.validate.Struct(request)
	if err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Email Field", nil)
	}
	err = database.AddBlockedEmail(request.Email)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Adding Email", err)
	}
	return c.NoContent(http.StatusOK)
}

func (h Handler) GetBannedEmails(c *echo.Context) error {
	if c.Request().Method != http.MethodGet {
		return getAPIError(c, http.StatusBadRequest, "Invalid Method", nil)
	}
	if ok, err := requireWriteKey(c); !ok {
		return err
	}
	emails, err := database.GetBlockedEmails()
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Fetching Blocked Emails", err)
	}
	return c.JSON(http.StatusOK, types.GetBannedEmailsResponse{
		Emails: emails,
	})
}

func (h Handler) RemoveBannedEmail(c *echo.Context) error {
	if c.Request().Method != http.MethodPost {
		return getAPIError(c, http.StatusBadRequest, "Invalid Method", nil)
	}
	// No need for keys for any of these calls
	var request types.ModifyBannedEmailRequest
	if err := c.Bind(&request); err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Request Body", err)
	}
	err := h.validate.Struct(request)
	if err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Email Field", nil)
	}
	err = database.UnblockEmail(request.Email)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Unblocking Email", err)
	}
	return c.NoContent(http.StatusOK)
}

