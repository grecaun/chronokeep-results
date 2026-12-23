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
	"database/sql"
	"fmt"
	"time"
)

// ReplaceCourses saves an event year's distances, segments, and courses in place of all the ones it has.
// Nothing's changed if any of them can't be saved.
func (m *MySQL) ReplaceCourses(eventYearID int64, distances []types.Distance, segments []types.Segment, courses []types.Course) error {
	db, err := m.GetDB()
	if err != nil {
		return err
	}
	// this saves everything at once, so it gets longer than most
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*15)
	defer cancelfunc()
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("unable to start transaction: %v", err)
	}
	// does nothing once the transaction is committed; otherwise frees its connection
	defer tx.Rollback()
	_, err = deleteCourses(ctx, tx, eventYearID)
	if err != nil {
		return err
	}
	for _, dist := range distances {
		_, err = tx.ExecContext(
			ctx,
			"INSERT INTO distances("+
				"event_year_id, "+
				"distance_name, "+
				"certification, "+
				"distance_value, "+
				"distance_unit"+
				") VALUES (?,?,?,?,?) "+
				"ON DUPLICATE KEY UPDATE "+
				"certification=VALUES(certification), "+
				"distance_value=VALUES(distance_value), "+
				"distance_unit=VALUES(distance_unit)"+
				";",
			eventYearID,
			dist.Name,
			dist.Certification,
			dist.DistanceValue,
			dist.DistanceUnit,
		)
		if err != nil {
			return fmt.Errorf("error adding distance to database: %v", err)
		}
	}
	for _, seg := range segments {
		_, err = tx.ExecContext(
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
			return fmt.Errorf("error adding segment to database: %v", err)
		}
	}
	for _, course := range courses {
		_, err = tx.ExecContext(
			ctx,
			"INSERT INTO courses("+
				"event_year_id, "+
				"distance_name, "+
				"gpx"+
				") VALUES (?,?,?) "+
				"ON DUPLICATE KEY UPDATE "+
				"gpx=VALUES(gpx)"+
				";",
			eventYearID,
			course.DistanceName,
			course.GPX,
		)
		if err != nil {
			return fmt.Errorf("error adding course to database: %v", err)
		}
	}
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("error committing transaction: %v", err)
	}
	return nil
}

// GetCourse gives the course of one of an event year's distances, or nil if it doesn't have one.
func (m *MySQL) GetCourse(eventYearID int64, distance string) (*types.Course, error) {
	db, err := m.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.QueryContext(
		ctx,
		"SELECT course_id, distance_name, gpx "+
			"FROM courses WHERE event_year_id=? AND distance_name=?;",
		eventYearID,
		distance,
	)
	if err != nil {
		return nil, fmt.Errorf("error retrieving course: %v", err)
	}
	defer res.Close()
	if res.Next() {
		var course types.Course
		err := res.Scan(
			&course.Identifier,
			&course.DistanceName,
			&course.GPX,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting course: %v", err)
		}
		return &course, nil
	}
	// a read that was cut short looks like there isn't one
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("error reading course: %v", err)
	}
	return nil, nil
}

func (m *MySQL) GetCourses(eventYearID int64) ([]types.Course, error) {
	db, err := m.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.QueryContext(
		ctx,
		"SELECT course_id, distance_name, gpx "+
			"FROM courses WHERE event_year_id=?;",
		eventYearID,
	)
	if err != nil {
		return nil, fmt.Errorf("error retrieving courses: %v", err)
	}
	defer res.Close()
	output := make([]types.Course, 0)
	for res.Next() {
		var course types.Course
		err := res.Scan(
			&course.Identifier,
			&course.DistanceName,
			&course.GPX,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting course: %v", err)
		}
		output = append(output, course)
	}
	// a read that was cut short looks like it's done
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("error reading courses: %v", err)
	}
	return output, nil
}

// DeleteCourses removes an event year's distances, segments, and courses, and gives how many there were.
func (m *MySQL) DeleteCourses(eventYearID int64) (int64, error) {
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
	count, err := deleteCourses(ctx, tx, eventYearID)
	if err != nil {
		return 0, err
	}
	err = tx.Commit()
	if err != nil {
		return 0, fmt.Errorf("error committing transaction: %v", err)
	}
	return count, nil
}

// deleteCourses removes an event year's distances, segments, and courses as part of a transaction.
func deleteCourses(ctx context.Context, tx *sql.Tx, eventYearID int64) (int64, error) {
	var count int64 = 0
	for _, table := range []string{"courses", "segments", "distances"} {
		res, err := tx.ExecContext(
			ctx,
			"DELETE FROM "+table+" WHERE event_year_id=?;",
			eventYearID,
		)
		if err != nil {
			return 0, fmt.Errorf("error deleting %s: %v", table, err)
		}
		affected, err := res.RowsAffected()
		if err != nil {
			return 0, fmt.Errorf("error fetching rows affected from %s deletion: %v", table, err)
		}
		count += affected
	}
	return count, nil
}
