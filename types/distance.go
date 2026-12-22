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

import "github.com/go-playground/validator/v10"

// Distance is one of an event year's distances. Its length is only known when it was uploaded with
// the courses.
type Distance struct {
	Identifier    int64   `json:"-"`
	Name          string  `json:"name" validate:"required"`
	Certification string  `json:"certification" validate:"required"`
	DistanceValue float64 `json:"distance_value" validate:"gte=0"`
	DistanceUnit  string  `json:"distance_unit" validate:"max=12"`
}

func (d *Distance) Validate(validate *validator.Validate) error {
	return validate.Struct(d)
}

// ValidateForCourse checks a distance that's uploaded with the courses. Those don't need a certification.
func (d *Distance) ValidateForCourse(validate *validator.Validate) error {
	return validate.StructExcept(d, "Certification")
}

func (d Distance) Equals(other Distance) bool {
	return d.Name == other.Name &&
		d.Certification == other.Certification &&
		d.DistanceValue == other.DistanceValue &&
		d.DistanceUnit == other.DistanceUnit
}

