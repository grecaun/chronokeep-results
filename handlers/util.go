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
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
	log "github.com/sirupsen/logrus"
)

// APIError holds information on an error from the API
type APIError struct {
	Message string `json:"message,omitempty"`
}

func getAPIError(c *echo.Context, code int, message string, err error) error {
	log.WithFields(log.Fields{
		"message": message,
		"error":   err,
		"code":    code,
	}).Error("API Error.")
	return c.JSON(code, APIError{Message: message})
}

func retrieveKey(r *http.Request) (*string, error) {
	bearToken := r.Header.Get("Authorization")
	strArr := strings.Split(bearToken, " ")
	if len(strArr) != 2 {
		return nil, errors.New("unknown authorization header")
	}
	return &strArr[1], nil
}

// verifyToken asks the accounts API whose access token a request has, and returns the account
// results keeps for it, with its type on results.
func verifyToken(r *http.Request) (*types.Account, error) {
	token, err := retrieveKey(r)
	if err != nil {
		return nil, err
	}
	authAccount, accessType, err := accountsAPI.Verify(*token)
	if err != nil {
		return nil, err
	}
	return localAccount(*authAccount, accessType)
}

// localAccount returns the account results keeps for an account in the accounts API, making it
// the first time it's seen. An account that was here before logging in moved to the accounts API
// is found by its email and tied to its accounts API id. Its name, email and type are kept the same
// as the accounts API's.
//
// The accounts API decides who has an email, so no other row keeps this account's email: a row tied
// to another accounts API account, or one deleted here, gives it up for one nobody can have. A row
// tied to an account is found by its id, so it gets its email back the next time that account is
// seen.
func localAccount(authAccount auth.Account, accessType string) (*types.Account, error) {
	account, err := database.GetAccountByAuthID(authAccount.Identifier)
	if err != nil {
		return nil, err
	}
	if account == nil {
		account, err = database.GetAccount(authAccount.Email)
		if err != nil {
			return nil, err
		}
		// A row tied to another accounts API account isn't this one's, even with its email. That
		// account has changed its email or been deleted.
		if account != nil && account.AuthIdentifier != 0 {
			account = nil
		}
	}
	if account == nil {
		deleted, err := database.GetDeletedAccount(authAccount.Email)
		if err != nil {
			return nil, err
		}
		// An account deleted here comes back if it's the same accounts API account.
		if deleted != nil && deleted.AuthIdentifier == authAccount.Identifier {
			err = database.ReleaseEmail(authAccount.Email, deleted.Identifier)
			if err != nil {
				return nil, err
			}
			err = database.ResurrectAccount(authAccount.Email)
			if err != nil {
				return nil, err
			}
			account, err = database.GetAccountByID(deleted.Identifier)
			if err != nil {
				return nil, err
			}
		}
	}
	if account == nil || account.Email != authAccount.Email {
		var keep int64
		if account != nil {
			keep = account.Identifier
		}
		err = database.ReleaseEmail(authAccount.Email, keep)
		if err != nil {
			return nil, err
		}
	}
	updated := types.Account{
		Name:           authAccount.Name,
		Email:          authAccount.Email,
		Type:           accessType,
		AuthIdentifier: authAccount.Identifier,
	}
	if account == nil {
		return database.AddAccount(updated)
	}
	updated.Identifier = account.Identifier
	if !account.Equals(&updated) || account.AuthIdentifier != updated.AuthIdentifier {
		err = database.UpdateAccount(updated)
		if err != nil {
			return nil, err
		}
	}
	return &updated, nil
}

// findAccount finds the account results keeps for an email, making it if results hasn't seen it yet. It asks
// the accounts API who has the email, since a row here can still have the email of an account
// that's changed it or been deleted. It returns nil if there's no such account, or it can't use
// results.
func findAccount(email string) (*types.Account, error) {
	authAccount, err := accountsAPI.GetAccount(email)
	if errors.Is(err, auth.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	accessType := authAccount.ServiceType()
	if accessType == "" {
		return nil, nil
	}
	return localAccount(*authAccount, accessType)
}

func getLimit(limit *int) int {
	if limit == nil || *limit < 0 {
		return 0
	}
	return *limit
}

// getPage converts the 1-indexed page from a request into the 0-indexed page used
// by the database. Unset, zero, or negative pages all map to the first page.
func getPage(page *int) int {
	if page == nil || *page < 1 {
		return 0
	}
	return *page - 1
}

// mostRecentYear returns the latest event year that has already started. If every
// year is in the future it returns the earliest upcoming year. Returns nil when no
// years are given.
func mostRecentYear(years []types.EventYear, now time.Time) *types.EventYear {
	var recent, upcoming *types.EventYear
	for i := range years {
		y := &years[i]
		if y.DateTime.Before(now) {
			if recent == nil || recent.DateTime.Before(y.DateTime) {
				recent = y
			}
		} else if upcoming == nil || y.DateTime.Before(upcoming.DateTime) {
			upcoming = y
		}
	}
	if recent != nil {
		return recent
	}
	return upcoming
}

// shortenMobiles makes phone numbers short enough to save. If one can't be, it returns a message saying
// whose, since it would stop everyone sent along with them from being saved.
func shortenMobiles(parts []types.Participant) string {
	for i := range parts {
		if !parts[i].ShortenMobile() {
			return "Phone Number Too Long For Bib " + parts[i].Bib
		}
	}
	return ""
}
