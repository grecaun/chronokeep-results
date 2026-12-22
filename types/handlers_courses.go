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

type GetCoursesResponse struct {
	Distances []Distance `json:"distances"`
	Segments  []Segment  `json:"segments"`
	Courses   []Course   `json:"courses"`
}

type DeleteCoursesResponse struct {
	Count int64 `json:"count"`
}

/*
	Requests
*/

type GetCoursesRequest struct {
	Slug string  `json:"slug"`
	Year *string `json:"year"`
}

type AddCoursesRequest struct {
	Slug      string     `json:"slug"`
	Year      string     `json:"year"`
	Distances []Distance `json:"distances"`
	Segments  []Segment  `json:"segments"`
	Courses   []Course   `json:"courses"`
}

type DeleteCoursesRequest struct {
	Slug string `json:"slug"`
	Year string `json:"year"`
}
