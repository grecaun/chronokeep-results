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

package postgres

import (
	"chronokeep/results/types"
	"context"
	"errors"
	"fmt"
	"time"
)

// GetEventYear Gets an event year for an event with a slug and a specific year.
func (p *Postgres) GetEventYear(event_slug, year string) (*types.EventYear, error) {
	db, err := p.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.Query(
		ctx,
		"SELECT event_year_id, event_id, year, date_time, days_allowed, ranking_type, time_zone FROM event_year NATURAL JOIN event WHERE slug=$1 AND year=$2 AND year_deleted=FALSE;",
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
func (p *Postgres) oldGetEventYear(event_slug, year string) (*types.EventYear, error) {
	db, err := p.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.Query(
		ctx,
		"SELECT event_year_id, event_id, year, date_time FROM event_year NATURAL JOIN event WHERE slug=$1 AND year=$2 AND year_deleted=FALSE;",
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
func (p *Postgres) GetEventYears(event_slug string) ([]types.EventYear, error) {
	db, err := p.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.Query(
		ctx,
		"SELECT event_year_id, event_id, year, date_time, days_allowed, ranking_type, time_zone FROM event_year NATURAL JOIN event WHERE slug=$1 AND year_deleted=FALSE;",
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
func (p *Postgres) GetAllEventYears() ([]types.EventYear, error) {
	db, err := p.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.Query(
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
func (p *Postgres) AddEventYear(year types.EventYear) (*types.EventYear, error) {
	db, err := p.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	var id int64
	err = db.QueryRow(
		ctx,
		"INSERT INTO event_year(event_id, year, date_time, days_allowed, ranking_type, time_zone) VALUES ($1, $2, $3, $4, $5, $6) RETURNING (event_year_id);",
		year.EventIdentifier,
		year.Year,
		year.DateTime,
		year.DaysAllowed,
		year.RankingType,
		year.TimeZone,
	).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("unable to add event year: %v", err)
	}
	if id == 0 {
		return nil, errors.New("id value set to 0")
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

// AddEventYear Adds an event year to the database.
func (p *Postgres) oldAddEventYear(year types.EventYear) (*types.EventYear, error) {
	db, err := p.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	var id int64
	err = db.QueryRow(
		ctx,
		"INSERT INTO event_year(event_id, year, date_time) VALUES ($1, $2, $3) RETURNING (event_year_id);",
		year.EventIdentifier,
		year.Year,
		year.DateTime,
	).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("unable to add event year: %v", err)
	}
	if id == 0 {
		return nil, errors.New("id value set to 0")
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
func (p *Postgres) DeleteEventYear(year types.EventYear) error {
	db, err := p.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	_, err = db.Exec(
		ctx,
		"UPDATE event_year SET year_deleted=TRUE WHERE event_year_id=$1",
		year.Identifier,
	)
	if err != nil {
		return fmt.Errorf("error deleting event year: %v", err)
	}
	return nil
}

// UpdateEventYear Updates an Event Year information in the database. Year cannot be changed once set.
func (p *Postgres) UpdateEventYear(year types.EventYear) error {
	db, err := p.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	_, err = db.Exec(
		ctx,
		"UPDATE event_year SET date_time=$1, days_allowed=$3, ranking_type=$4, time_zone=$5 WHERE event_year_id=$2",
		year.DateTime,
		year.Identifier,
		year.DaysAllowed,
		year.RankingType,
		year.TimeZone,
	)
	if err != nil {
		return fmt.Errorf("error updating event year: %v", err)
	}
	return nil
}

