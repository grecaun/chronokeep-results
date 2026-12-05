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
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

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
	_, ok, err := checkWriteKey(c)
	return ok, err
}

// requireAdminWriteKey checks that the request has a valid, unexpired write or delete key that belongs
// to an admin account. Only the person who blocked an email or an admin can take it off the list, so a
// timer's key can't sign someone back up.
// It returns false after sending the error response.
func requireAdminWriteKey(c *echo.Context) (bool, error) {
	mkey, ok, err := checkWriteKey(c)
	if !ok {
		return ok, err
	}
	if mkey.Account.Type != "admin" {
		return false, getAPIError(c, http.StatusUnauthorized, "Key Not Allowed", errors.New("not an admin key"))
	}
	return true, nil
}

// checkWriteKey does the checks for requireWriteKey and gives back the key and its account.
func checkWriteKey(c *echo.Context) (*types.MultiKey, bool, error) {
	k, err := retrieveKey(c.Request())
	if err != nil || k == nil {
		return nil, false, getAPIError(c, http.StatusUnauthorized, "Error Getting Key From Authorization Header", err)
	}
	mkey, err := getKeyAndAccount(*k)
	if err != nil {
		return nil, false, getAPIError(c, http.StatusInternalServerError, "Error Retrieving Key/Account", err)
	}
	if mkey == nil || mkey.Key == nil || mkey.Account == nil {
		return nil, false, getAPIError(c, http.StatusUnauthorized, "Key/Account Not Found", nil)
	}
	if mkey.Key.Expired() {
		return nil, false, getAPIError(c, http.StatusUnauthorized, "Expired Key", nil)
	}
	if !mkey.Key.IsAllowed(c.Request().Referer()) {
		return nil, false, getAPIError(c, http.StatusUnauthorized, "Host Not Allowed", nil)
	}
	if mkey.Key.Type != "write" && mkey.Key.Type != "delete" {
		return nil, false, getAPIError(c, http.StatusUnauthorized, "Key Not Allowed", errors.New("read key not allowed"))
	}
	return mkey, true, nil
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
	added, err := database.AddBlockedEmail(request.Email)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Adding Email", err)
	}
	// Only whoever puts an email on the list gets a token that takes it off again. Anyone else
	// could otherwise unblock an email someone else had blocked, just by blocking it again. They
	// get a token that looks the same but doesn't work, so this doesn't show who's on the list.
	expires := time.Now().Add(resubscribeWindow).Unix()
	token := resubscribeToken(request.Email, expires)
	if !added {
		token, err = decoyResubscribeToken(expires)
		if err != nil {
			return getAPIError(c, http.StatusInternalServerError, "Error Adding Email", err)
		}
	}
	return c.JSON(http.StatusOK, types.AddBannedEmailResponse{
		Token: token,
	})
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
	var request types.ModifyBannedEmailRequest
	if err := c.Bind(&request); err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Request Body", err)
	}
	err := h.validate.Struct(request)
	if err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Email Field", nil)
	}
	// Only the person who just unsubscribed, or an admin's write key, can put an email back on the list.
	if !validResubscribeToken(request.Email, request.Token, time.Now()) {
		if c.Request().Header.Get("Authorization") == "" {
			return getAPIError(c, http.StatusUnauthorized, "Resubscribe Link Expired", nil)
		}
		if ok, err := requireAdminWriteKey(c); !ok {
			return err
		}
	}
	err = database.UnblockEmail(request.Email)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Unblocking Email", err)
	}
	return c.NoContent(http.StatusOK)
}

// resubscribeWindow is how long the link to undo an unsubscribe works.
const resubscribeWindow = time.Hour * 24

// resubscribeToken signs an email address and when the token expires, in Unix seconds, so only someone
// who just unsubscribed the address can take it off the blocked list again. The email is signed
// exactly as it was blocked, since that's the only way it's taken off the list: a token for one
// case of an address can't take off another case someone else blocked.
func resubscribeToken(email string, expires int64) string {
	mac := hmac.New(sha256.New, []byte(config.SecretKey))
	fmt.Fprintf(mac, "resubscribe:%v:%v", email, expires)
	return fmt.Sprintf("%v.%v", expires, hex.EncodeToString(mac.Sum(nil)))
}

// decoyResubscribeToken looks like a resubscribe token but takes nothing off the list.
func decoyResubscribeToken(expires int64) (string, error) {
	value := make([]byte, sha256.Size)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return fmt.Sprintf("%v.%v", expires, hex.EncodeToString(value)), nil
}

// validResubscribeToken checks that a token was made for the email and hasn't expired.
func validResubscribeToken(email, token string, now time.Time) bool {
	expiresText, _, ok := strings.Cut(token, ".")
	if !ok {
		return false
	}
	expires, err := strconv.ParseInt(expiresText, 10, 64)
	if err != nil || expires < now.Unix() {
		return false
	}
	return hmac.Equal([]byte(token), []byte(resubscribeToken(email, expires)))
}

