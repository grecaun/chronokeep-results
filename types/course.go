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

// Course is the route of one of an event year's distances. The GPX has the line on the map, and where
// the distance's segments are on it.
type Course struct {
	Identifier   int64  `json:"-"`
	DistanceName string `json:"distance_name" validate:"required"`
	GPX          string `json:"gpx" validate:"required,max=4000000"`
}

func (c *Course) Validate(validate *validator.Validate) error {
	return validate.Struct(c)
}

func (c Course) Equals(other Course) bool {
	return c.DistanceName == other.DistanceName &&
		c.GPX == other.GPX
}
