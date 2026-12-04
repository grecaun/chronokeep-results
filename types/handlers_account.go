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

// GetAccountResponse Struct used for the response of the Get Account Request.
type GetAccountResponse struct {
	Account        Account   `json:"account"`
	Keys           []Key     `json:"keys"`
	Events         []Event   `json:"events"`
	LinkedAccounts []Account `json:"linked"`
}

// GetAllAccountsResponse Struct used to get all of the accounts.
type GetAllAccountsResponse struct {
	Accounts []Account `json:"accounts"`
}

// ModifyAccountResponse Struct used to respond to add/update account requests.
type ModifyAccountResponse struct {
	Account Account `json:"account"`
}

/*
	Requests
*/

// GetAccountRequest Struct used to request information about a specific account.
type GetAccountRequest struct {
	Email *string `json:"email"`
}

// GetAccountLinksResponse Struct used to respond with every link between two accounts.
type GetAccountLinksResponse struct {
	Links []AccountLink `json:"links"`
}

// AddLinkedAccountRequest Struct used to make a registration account linked to your own.
type AddLinkedAccountRequest struct {
	Name     string `json:"name" validate:"required"`
	Email    string `json:"email" validate:"email,required"`
	Password string `json:"password"`
}

// DeleteAccountRequest Struct used to name an account to link or unlink.
type DeleteAccountRequest struct {
	Email string `json:"email" validate:"email,required"`
}
