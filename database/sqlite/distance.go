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

func (s *SQLite) AddDistances(eventYearID int64, distances []types.Distance) ([]types.Distance, error) {
	db, err := s.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	tx, err := db.Begin()
	if err != nil {
		return nil, fmt.Errorf("unable to start transaction: %v", err)
	}
	// does nothing once the transaction is committed; otherwise frees its connection
	defer tx.Rollback()
	distancestmt, err := tx.PrepareContext(
		ctx,
		"INSERT INTO distances("+
			"event_year_id, "+
			"distance_name, "+
			"certification"+
			") VALUES ($1,$2,$3) "+
			"ON CONFLICT (event_year_id, distance_name) DO UPDATE SET "+
			"certification=$3"+
			";",
	)
	if err != nil {
		return nil, fmt.Errorf("error preparing statement for adding distances: %v", err)
	}
	for _, dist := range distances {
		_, err = distancestmt.ExecContext(
			ctx,
			eventYearID,
			dist.Name,
			dist.Certification,
		)
		if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("error adding distance to database: %v", err)
		}
	}
	err = tx.Commit()
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("error committing transaction: %v", err)
	}
	output := make([]types.Distance, 0)
	for _, dist := range distances {
		output = append(output, types.Distance{
			Name:          dist.Name,
			Certification: dist.Certification,
		})
	}
	return output, nil
}

func (s *SQLite) GetDistance(eventYearID int64, dist_name string) (*types.Distance, error) {
	db, err := s.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.QueryContext(
		ctx,
		"SELECT distance_id, distance_name, certification, distance_value, distance_unit "+
			"FROM distances WHERE event_year_id=$1 AND distance_name=$2;",
		eventYearID,
		dist_name,
	)
	if err != nil {
		return nil, fmt.Errorf("error retrieving distances: %v", err)
	}
	defer res.Close()
	if res.Next() {
		var dist types.Distance
		err := res.Scan(
			&dist.Identifier,
			&dist.Name,
			&dist.Certification,
			&dist.DistanceValue,
			&dist.DistanceUnit,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting distance: %v", err)
		}
		return &dist, nil
	}
	// a read that was cut short looks like there isn't one
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("error reading distances: %v", err)
	}
	return nil, nil
}

func (s *SQLite) GetDistances(eventYearID int64) ([]types.Distance, error) {
	db, err := s.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.QueryContext(
		ctx,
		"SELECT distance_id, distance_name, certification, distance_value, distance_unit "+
			"FROM distances WHERE event_year_id=$1;",
		eventYearID,
	)
	if err != nil {
		return nil, fmt.Errorf("error retrieving distances: %v", err)
	}
	defer res.Close()
	output := make([]types.Distance, 0)
	for res.Next() {
		var dist types.Distance
		err := res.Scan(
			&dist.Identifier,
			&dist.Name,
			&dist.Certification,
			&dist.DistanceValue,
			&dist.DistanceUnit,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting distance: %v", err)
		}
		output = append(output, dist)
	}
	// a read that was cut short looks like it's done
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("error reading distances: %v", err)
	}
	return output, nil
}

func (s *SQLite) DeleteDistances(eventYearID int64) (int64, error) {
	db, err := s.GetDB()
	if err != nil {
		return 0, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	tx, err := db.Begin()
	if err != nil {
		return 0, fmt.Errorf("error starting transaction: %v", err)
	}
	// does nothing once the transaction is committed; otherwise frees its connection
	defer tx.Rollback()
	res, err := tx.ExecContext(
		ctx,
		"DELETE FROM distances WHERE event_year_id=$1",
		eventYearID,
	)
	if err != nil {
		tx.Rollback()
		return 0, fmt.Errorf("error deleting distances: %v", err)
	}
	count, err := res.RowsAffected()
	if err != nil {
		tx.Rollback()
		return 0, fmt.Errorf("error fetching rows affected from distances deletion: %v", err)
	}
	err = tx.Commit()
	if err != nil {
		tx.Rollback()
		return 0, fmt.Errorf("error committing transaction: %v", err)
	}
	return count, nil
}

