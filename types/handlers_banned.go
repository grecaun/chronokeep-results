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

type GetBannedPhonesResponse struct {
	Phones []string `json:"phones"`
}

type GetBannedEmailsResponse struct {
	Emails []string `json:"emails"`
}

// AddBannedEmailResponse has a token that lets the email be unblocked again for a while, so someone
// who unsubscribed by mistake can undo it.
type AddBannedEmailResponse struct {
	Token string `json:"token"`
}

/*
	Requests
*/

type ModifyBannedPhoneRequest struct {
	Phone string `json:"phone" validate:"required"`
}

type ModifyBannedEmailRequest struct {
	Email string `json:"email" validate:"email,required"`
	// Token is the token from adding the email, needed to unblock it without a write key.
	Token string `json:"token,omitempty"`
}

