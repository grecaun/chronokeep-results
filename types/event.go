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

import (
	"errors"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
)

// Event is a structure holding the information regarding an event that can span
// multiple years
type Event struct {
	AccountIdentifier int64      `json:"-"`
	Identifier        int64      `json:"-"`
	Name              string     `json:"name" validate:"required"`
	CertificateName   string     `json:"cert_name"`
	Slug              string     `json:"slug" validate:"required"`
	Website           string     `json:"website"`
	Image             string     `json:"image"`
	ContactEmail      string     `json:"contact_email" validate:"omitempty,email"`
	AccessRestricted  bool       `json:"access_restricted"`
	Type              string     `json:"type"`
	RecentTime        *time.Time `json:"recent_time"`
}

type EventVers1 struct {
	Name             string `json:"name"`
	Slug             string `json:"slug"`
	Website          string `json:"website"`
	Image            string `json:"image"`
	ContactEmail     string `json:"contact_email"`
	AccessRestricted bool   `json:"access_restricted"`
	Type             string `json:"type"`
}

func (e *Event) ConvertToVers1() EventVers1 {
	return EventVers1{
		Name:             e.Name,
		Slug:             e.Slug,
		Website:          e.Website,
		Image:            e.Image,
		ContactEmail:     e.ContactEmail,
		AccessRestricted: e.AccessRestricted,
		Type:             e.Type,
	}
}

// Equals Returns true if all fields other than the Identifier fields are equal.
func (e *Event) Equals(other *Event) bool {
	return e.Name == other.Name &&
		e.CertificateName == other.CertificateName &&
		e.Slug == other.Slug &&
		e.Website == other.Website &&
		e.Image == other.Image &&
		e.ContactEmail == other.ContactEmail &&
		e.AccessRestricted == other.AccessRestricted &&
		e.Type == other.Type
}

// Validate Ensures valid information in the structure.
func (e *Event) Validate(validate *validator.Validate) error {
	e.Slug = strings.ToLower(e.Slug)
	if !validSlug(e.Slug) {
		return errors.New("invalid slug (only letters, numbers, and - character allowed)")
	}
	if !validEventName(e.Name) {
		return errors.New("invalid event name (only letters, numbers, ', /, and spaces allowed)")
	}
	valid := false
	switch e.Type {
	case "distance":
		valid = true
	case "time":
		valid = true
	case "backyardultra":
		valid = true
	case "mixed":
		valid = true
	}
	if !valid {
		return errors.New("invalid event type specified")
	}
	err := validate.Var(e.Website, "url")
	if e.Website != "" && err != nil {
		return errors.New("invalid website url")
	}
	err = validate.Var(e.Image, "url")
	if e.Image != "" && err != nil {
		return errors.New("invalid image url")
	}
	return validate.Struct(e)
}

