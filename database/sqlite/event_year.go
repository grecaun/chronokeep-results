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

package sqlite

import (
	"chronokeep/results/types"
	"context"
	"fmt"
	"time"
)

// GetEventYear Gets an event year for an event with a slug and a specific year.
func (s *SQLite) GetEventYear(event_slug, year string) (*types.EventYear, error) {
	db, err := s.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.QueryContext(
		ctx,
		"SELECT event_year_id, event_id, year, date_time, days_allowed, ranking_type, time_zone FROM event_year NATURAL JOIN event WHERE slug=? AND year=? AND year_deleted=FALSE;",
		event_slug,
		year,
	)
	if err != nil {
		return nil, fmt.Errorf("error retrieving event year: %v", err)
	}
	defer res.Close()
	var outEventYear types.EventYear
	if res.Next() {
		err := res.Scan(
			&outEventYear.Identifier,
			&outEventYear.EventIdentifier,
			&outEventYear.Year,
			&outEventYear.DateTime,
			&outEventYear.DaysAllowed,
			&outEventYear.RankingType,
			&outEventYear.TimeZone,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting event year: %v", err)
		}
	} else {
		// a read that was cut short looks like there isn't one
		if err := res.Err(); err != nil {
			return nil, fmt.Errorf("error reading event year: %v", err)
		}
		return nil, nil
	}
	return &outEventYear, nil
}

// oldGetEventYear Gets an event year for an event with a slug and a specific year.
func (s *SQLite) oldGetEventYear(event_slug, year string) (*types.EventYear, error) {
	db, err := s.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.QueryContext(
		ctx,
		"SELECT event_year_id, event_id, year, date_time FROM event_year NATURAL JOIN event WHERE slug=? AND year=? AND year_deleted=FALSE;",
		event_slug,
		year,
	)
	if err != nil {
		return nil, fmt.Errorf("error retrieving event year: %v", err)
	}
	defer res.Close()
	var outEventYear types.EventYear
	if res.Next() {
		err := res.Scan(
			&outEventYear.Identifier,
			&outEventYear.EventIdentifier,
			&outEventYear.Year,
			&outEventYear.DateTime,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting event year: %v", err)
		}
	} else {
		// a read that was cut short looks like there isn't one
		if err := res.Err(); err != nil {
			return nil, fmt.Errorf("error reading event year: %v", err)
		}
		return nil, nil
	}
	return &outEventYear, nil
}

// GetEventYears Gets all event years for a specific event based on the slug.
func (s *SQLite) GetEventYears(event_slug string) ([]types.EventYear, error) {
	db, err := s.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.QueryContext(
		ctx,
		"SELECT event_year_id, event_id, year, date_time, days_allowed, ranking_type, time_zone FROM event_year NATURAL JOIN event WHERE slug=? AND year_deleted=FALSE;",
		event_slug,
	)
	if err != nil {
		return nil, fmt.Errorf("error retrieving event years: %v", err)
	}
	defer res.Close()
	var outEventYears []types.EventYear
	for res.Next() {
		var year types.EventYear
		err := res.Scan(
			&year.Identifier,
			&year.EventIdentifier,
			&year.Year,
			&year.DateTime,
			&year.DaysAllowed,
			&year.RankingType,
			&year.TimeZone,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting event year: %v", err)
		}
		outEventYears = append(outEventYears, year)
	}
	// a read that was cut short looks like it's done
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("error reading event years: %v", err)
	}
	return outEventYears, nil
}

// GetAllEventYears Gets all event years.
func (s *SQLite) GetAllEventYears() ([]types.EventYear, error) {
	db, err := s.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.QueryContext(
		ctx,
		"SELECT event_year_id, event_id, year, date_time, days_allowed, ranking_type, time_zone FROM event_year NATURAL JOIN event WHERE year_deleted=FALSE;",
	)
	if err != nil {
		return nil, fmt.Errorf("error retrieving event years: %v", err)
	}
	defer res.Close()
	var outEventYears []types.EventYear
	for res.Next() {
		var year types.EventYear
		err := res.Scan(
			&year.Identifier,
			&year.EventIdentifier,
			&year.Year,
			&year.DateTime,
			&year.DaysAllowed,
			&year.RankingType,
			&year.TimeZone,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting event year: %v", err)
		}
		outEventYears = append(outEventYears, year)
	}
	// a read that was cut short looks like it's done
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("error reading event years: %v", err)
	}
	return outEventYears, nil
}

// AddEventYear Adds an event year to the database.
func (s *SQLite) AddEventYear(year types.EventYear) (*types.EventYear, error) {
	db, err := s.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.ExecContext(
		ctx,
		"INSERT INTO event_year(event_id, year, date_time, days_allowed, ranking_type, time_zone) VALUES (?, ?, ?, ?, ?, ?);",
		year.EventIdentifier,
		year.Year,
		year.DateTime,
		year.DaysAllowed,
		year.RankingType,
		year.TimeZone,
	)
	if err != nil {
		return nil, fmt.Errorf("unable to add event year: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("unable to determine ID for event year: %v", err)
	}
	return &types.EventYear{
		Identifier:      id,
		EventIdentifier: year.EventIdentifier,
		Year:            year.Year,
		DateTime:        year.DateTime,
		DaysAllowed:     year.DaysAllowed,
		RankingType:     year.RankingType,
		TimeZone:        year.TimeZone,
	}, nil
}

// oldAddEventYear Adds an event year to the database.
func (s *SQLite) oldAddEventYear(year types.EventYear) (*types.EventYear, error) {
	db, err := s.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.ExecContext(
		ctx,
		"INSERT INTO event_year(event_id, year, date_time) VALUES (?, ?, ?);",
		year.EventIdentifier,
		year.Year,
		year.DateTime,
	)
	if err != nil {
		return nil, fmt.Errorf("unable to add event year: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("unable to determine ID for event year: %v", err)
	}
	return &types.EventYear{
		Identifier:      id,
		EventIdentifier: year.EventIdentifier,
		Year:            year.Year,
		DateTime:        year.DateTime,
		DaysAllowed:     year.DaysAllowed,
		RankingType:     year.RankingType,
		TimeZone:        year.TimeZone,
	}, nil
}

// DeleteEventYear Deletes an EventYear from view, does not permanently delete from database.
// This does not cascade down.  Must be done manually.
func (s *SQLite) DeleteEventYear(year types.EventYear) error {
	db, err := s.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	_, err = db.ExecContext(
		ctx,
		"UPDATE event_year SET year_deleted=TRUE WHERE event_year_id=?",
		year.Identifier,
	)
	if err != nil {
		return fmt.Errorf("error deleting event year: %v", err)
	}
	return nil
}

// UpdateEventYear Updates an Event Year information in the database. Year cannot be changed once set.
func (s *SQLite) UpdateEventYear(year types.EventYear) error {
	db, err := s.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	_, err = db.ExecContext(
		ctx,
		"UPDATE event_year SET date_time=?, days_allowed=?, ranking_type=?, time_zone=? WHERE event_year_id=?",
		year.DateTime,
		year.DaysAllowed,
		year.RankingType,
		year.TimeZone,
		year.Identifier,
	)
	if err != nil {
		return fmt.Errorf("error updating event year: %v", err)
	}
	return nil
}

