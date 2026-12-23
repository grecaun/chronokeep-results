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

package mysql

import (
	"chronokeep/results/types"
	"context"
	"fmt"
	"time"
)

func (m *MySQL) AddSegments(eventYearID int64, segments []types.Segment) ([]types.Segment, error) {
	db, err := m.GetDB()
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
	segmentstmt, err := tx.PrepareContext(
		ctx,
		"INSERT INTO segments("+
			"event_year_id, "+
			"location_name, "+
			"distance_name, "+
			"segment_name, "+
			"segment_distance, "+
			"segment_distance_unit, "+
			"segment_gps, "+
			"segment_map_link"+
			") VALUES (?,?,?,?,?,?,?,?) "+
			"ON DUPLICATE KEY UPDATE "+
			"location_name=VALUES(location_name), "+
			"segment_distance=VALUES(segment_distance), "+
			"segment_distance_unit=VALUES(segment_distance_unit), "+
			"segment_gps=VALUES(segment_gps), "+
			"segment_map_link=VALUES(segment_map_link)"+
			";",
	)
	if err != nil {
		return nil, fmt.Errorf("error preparing statement for adding segments: %v", err)
	}
	for _, seg := range segments {
		_, err = segmentstmt.ExecContext(
			ctx,
			eventYearID,
			seg.Location,
			seg.DistanceName,
			seg.Name,
			seg.DistanceValue,
			seg.DistanceUnit,
			seg.GPS,
			seg.MapLink,
		)
		if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("error adding segment to database: %v", err)
		}
	}
	err = tx.Commit()
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("error committing transaction: %v", err)
	}
	output := make([]types.Segment, 0)
	for _, seg := range segments {
		output = append(output, types.Segment{
			Location:      seg.Location,
			DistanceName:  seg.DistanceName,
			Name:          seg.Name,
			DistanceValue: seg.DistanceValue,
			DistanceUnit:  seg.DistanceUnit,
			GPS:           seg.GPS,
			MapLink:       seg.MapLink,
		})
	}
	return output, nil
}

func (m *MySQL) GetDistanceSegments(eventYearID int64, distance string) ([]types.Segment, error) {
	db, err := m.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.QueryContext(
		ctx,
		"SELECT segment_id, location_name, distance_name, segment_name, "+
			"segment_distance, segment_distance_unit, segment_gps, "+
			"segment_map_link FROM segments WHERE event_year_id=? AND distance_name=?;",
		eventYearID,
		distance,
	)
	if err != nil {
		return nil, fmt.Errorf("error retrieving segments: %v", err)
	}
	defer res.Close()
	output := make([]types.Segment, 0)
	for res.Next() {
		var seg types.Segment
		err := res.Scan(
			&seg.Identifier,
			&seg.Location,
			&seg.DistanceName,
			&seg.Name,
			&seg.DistanceValue,
			&seg.DistanceUnit,
			&seg.GPS,
			&seg.MapLink,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting segment: %v", err)
		}
		output = append(output, seg)
	}
	// a read that was cut short looks like it's done
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("error reading segments: %v", err)
	}
	return output, nil
}

func (m *MySQL) GetSegments(eventYearID int64) ([]types.Segment, error) {
	db, err := m.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.QueryContext(
		ctx,
		"SELECT segment_id, location_name, distance_name, segment_name, "+
			"segment_distance, segment_distance_unit, segment_gps, "+
			"segment_map_link FROM segments WHERE event_year_id=?;",
		eventYearID,
	)
	if err != nil {
		return nil, fmt.Errorf("error retrieving segments: %v", err)
	}
	defer res.Close()
	output := make([]types.Segment, 0)
	for res.Next() {
		var seg types.Segment
		err := res.Scan(
			&seg.Identifier,
			&seg.Location,
			&seg.DistanceName,
			&seg.Name,
			&seg.DistanceValue,
			&seg.DistanceUnit,
			&seg.GPS,
			&seg.MapLink,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting segment: %v", err)
		}
		output = append(output, seg)
	}
	// a read that was cut short looks like it's done
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("error reading segments: %v", err)
	}
	return output, nil
}

func (m *MySQL) DeleteSegments(eventYearID int64) (int64, error) {
	db, err := m.GetDB()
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
		"DELETE FROM segments WHERE event_year_id=?",
		eventYearID,
	)
	if err != nil {
		tx.Rollback()
		return 0, fmt.Errorf("error deleting segments: %v", err)
	}
	count, err := res.RowsAffected()
	if err != nil {
		tx.Rollback()
		return 0, fmt.Errorf("error fetching rows affected from segments deletion: %v", err)
	}
	err = tx.Commit()
	if err != nil {
		tx.Rollback()
		return 0, fmt.Errorf("error committing transaction: %v", err)
	}
	return count, nil
}

