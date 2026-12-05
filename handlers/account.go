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
	"chronokeep/results/auth"
	"chronokeep/results/types"
	"errors"
	"fmt"
	"net/http"

	"github.com/labstack/echo/v5"
)

// Logging in, passwords and managing accounts happen in the accounts API. Results only answers
// questions about the accounts it keeps, and links registration accounts to the accounts that
// own events.

func (h Handler) GetAccount(c *echo.Context) error {
	var request types.GetAccountRequest
	err := c.Bind(&request)
	if err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Request", nil)
	}
	account, err := verifyToken(c.Request())
	if err != nil {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized Token", err)
	}
	// only allow admins to look at accounts not their own
	if account.Type != "admin" && request.Email != nil && account.Email != *request.Email {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", nil)
	}
	email := account.Email
	if request.Email != nil {
		theAccount, err := findAccount(*request.Email)
		if err != nil {
			return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Key Account", err)
		}
		if theAccount == nil {
			return getAPIError(c, http.StatusNotFound, "Account Not Found", nil)
		}
		email = theAccount.Email
	}
	// pull up the account we're giving information about
	account, err = database.GetAccount(email)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Database Error", err)
	}
	if account == nil {
		return getAPIError(c, http.StatusNotFound, "Account Not Found", nil)
	}
	keys, err := database.GetAccountKeys(email)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Database Error", err)
	}
	events, err := database.GetAccountEvents(email)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Database Error", err)
	}
	linked, err := database.GetLinkedAccounts(email)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Database Error", err)
	}
	return c.JSON(http.StatusOK, types.GetAccountResponse{
		Account:        *account,
		Keys:           keys,
		Events:         events,
		LinkedAccounts: linked,
	})
}


func (h Handler) GetAccounts(c *echo.Context) error {
	account, err := verifyToken(c.Request())
	if err != nil {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized Token", err)
	}
	if account == nil || account.Type != "admin" {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", nil)
	}
	accounts, err := database.GetAccounts()
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Database Error", err)
	}
	return c.JSON(http.StatusOK, types.GetAllAccountsResponse{
		Accounts: accounts,
	})
}


func (h Handler) LinkAccounts(c *echo.Context) error {
	var request types.DeleteAccountRequest
	err := c.Bind(&request)
	if err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Request", nil)
	}
	account, err := verifyToken(c.Request())
	if err != nil {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized Token", err)
	}
	// only allow admin/paid accounts to link accounts
	if account.Type != "admin" && account.Type != "paid" {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", nil)
	}
	err = h.validate.Struct(request)
	if err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Request", err)
	}
	subAccount, err := findAccount(request.Email)
	if err != nil || subAccount == nil {
		return getAPIError(c, http.StatusNotFound, "Account Not Found", errors.New("sub account not found"))
	}
	// linked accounts are only for registering people. Only admins are told why, so paid accounts
	// can't use this to find out which emails have other types of account.
	if "registration" != subAccount.Type {
		if account.Type == "admin" {
			return getAPIError(c, http.StatusBadRequest, "Only Registration Accounts Can Be Linked", nil)
		}
		return getAPIError(c, http.StatusNotFound, "Account Not Found", errors.New("sub account not a registration account"))
	}
	err = database.LinkAccounts(*account, *subAccount)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Database Error", err)
	}
	return c.JSON(http.StatusOK, types.ModifyAccountResponse{
		Account: *subAccount,
	})
}


// AddLinkedAccount makes a new registration account in the accounts API and links it to the account
// asking for it. Only admin and paid accounts can make them.
func (h Handler) AddLinkedAccount(c *echo.Context) error {
	var request types.AddLinkedAccountRequest
	err := c.Bind(&request)
	if err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Request", nil)
	}
	account, err := verifyToken(c.Request())
	if err != nil {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized Token", err)
	}
	// only allow admin/paid accounts to link accounts
	if account.Type != "admin" && account.Type != "paid" {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", nil)
	}
	err = h.validate.Struct(request)
	if err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Request", err)
	}
	if len(request.Password) < 8 {
		return getAPIError(c, http.StatusBadRequest, "Minimum Password Length (8) Not Met", nil)
	}
	_, err = accountsAPI.AddAccount(request.Name, request.Email, request.Password, "registration")
	if errors.Is(err, auth.ErrExists) {
		return getAPIError(c, http.StatusConflict, "Account Already Exists", err)
	}
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Unable To Add Account", err)
	}
	subAccount, err := findAccount(request.Email)
	if err != nil || subAccount == nil {
		return getAPIError(c, http.StatusInternalServerError, "Unable To Add Account", fmt.Errorf("error finding added account: %v", err))
	}
	err = database.LinkAccounts(*account, *subAccount)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Database Error", err)
	}
	return c.JSON(http.StatusOK, types.ModifyAccountResponse{
		Account: *subAccount,
	})
}

// GetAccountLinks lists every link between two accounts, so an admin can see whose each linked
// account is.
func (h Handler) GetAccountLinks(c *echo.Context) error {
	account, err := verifyToken(c.Request())
	if err != nil {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized Token", err)
	}
	if account.Type != "admin" {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", nil)
	}
	links, err := database.GetAllLinks()
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Database Error", err)
	}
	return c.JSON(http.StatusOK, types.GetAccountLinksResponse{
		Links: links,
	})
}

func (h Handler) UnlinkAccounts(c *echo.Context) error {
	var request types.DeleteAccountRequest
	err := c.Bind(&request)
	if err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Request", nil)
	}
	account, err := verifyToken(c.Request())
	if err != nil {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized Token", err)
	}
	err = h.validate.Struct(request)
	if err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Request", err)
	}
	subAccount, err := database.GetAccount(request.Email)
	if err != nil || subAccount == nil {
		return getAPIError(c, http.StatusNotFound, "Account Not Found", errors.New("sub account not found"))
	}
	err = database.UnlinkAccounts(*account, *subAccount)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Database Error", err)
	}
	return c.NoContent(http.StatusOK)
}
