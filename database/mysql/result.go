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

type ResultType int

// resultOrder always puts results in the same order, even the ones with the same time, so none are skipped or
// repeated between pages.
const resultOrder = "ORDER BY seconds ASC, milliseconds ASC, person_id ASC, location ASC, occurence ASC"

const (
	All ResultType = iota
	Finish
	Last
)

func (m *MySQL) getResultsInternal(eventYearID int64, bib *string, rtype ResultType, distance string, limit, page int) ([]types.Result, error) {
	db, err := m.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	var (
		res *sql.Rows
	)
	if bib != nil {
		if limit > 0 {
			res, err = db.QueryContext(
				ctx,
				"SELECT bib, first, last, age, gender, age_group, distance, seconds, milliseconds, "+
					"chip_seconds, chip_milliseconds, segment, location, occurence, ranking, age_ranking, "+
					"gender_ranking, finish, result_type, anonymous, alternate_id, local_time, division, "+
					"division_ranking, distance_type FROM result NATURAL JOIN person "+
					"WHERE event_year_id=? AND bib=? "+resultOrder+" LIMIT ? OFFSET ?;",
				eventYearID,
				bib,
				limit,
				page*limit,
			)
		} else {
			res, err = db.QueryContext(
				ctx,
				"SELECT bib, first, last, age, gender, age_group, distance, seconds, milliseconds, "+
					"chip_seconds, chip_milliseconds, segment, location, occurence, ranking, age_ranking, "+
					"gender_ranking, finish, result_type, anonymous, alternate_id, local_time, division, "+
					"division_ranking, distance_type FROM result NATURAL JOIN person "+
					"WHERE event_year_id=? AND bib=? "+resultOrder+";",
				eventYearID,
				bib,
			)
		}
	} else if distance != "" {
		if rtype == Finish {
			if limit > 0 {
				res, err = db.QueryContext(
					ctx,
					"SELECT bib, first, last, age, gender, age_group, distance, seconds, milliseconds, "+
						"chip_seconds, chip_milliseconds, segment, location, occurence, ranking, age_ranking, "+
						"gender_ranking, finish, result_type, anonymous, alternate_id, local_time, division, "+
						"division_ranking, distance_type FROM result NATURAL JOIN person "+
						"WHERE finish=TRUE AND event_year_id=? AND distance=? "+resultOrder+" LIMIT ? OFFSET ?;",
					eventYearID,
					distance,
					limit,
					page*limit,
				)
			} else {
				res, err = db.QueryContext(
					ctx,
					"SELECT bib, first, last, age, gender, age_group, distance, seconds, milliseconds, "+
						"chip_seconds, chip_milliseconds, segment, location, occurence, ranking, age_ranking, "+
						"gender_ranking, finish, result_type, anonymous, alternate_id, local_time, division, "+
						"division_ranking, distance_type FROM result NATURAL JOIN person "+
						"WHERE finish=TRUE AND event_year_id=? AND distance=? "+resultOrder+";",
					eventYearID,
					distance,
				)
			}
		} else if rtype == All {
			if limit > 0 {
				res, err = db.QueryContext(
					ctx,
					"SELECT bib, first, last, age, gender, age_group, distance, seconds, milliseconds, "+
						"chip_seconds, chip_milliseconds, segment, location, occurence, ranking, age_ranking, "+
						"gender_ranking, finish, result_type, anonymous, alternate_id, local_time, division, "+
						"division_ranking, distance_type FROM result NATURAL JOIN person "+
						"WHERE event_year_id=? AND distance=? "+resultOrder+" LIMIT ? OFFSET ?;",
					eventYearID,
					distance,
					limit,
					page*limit,
				)
			} else {
				res, err = db.QueryContext(
					ctx,
					"SELECT bib, first, last, age, gender, age_group, distance, seconds, milliseconds, "+
						"chip_seconds, chip_milliseconds, segment, location, occurence, ranking, age_ranking, "+
						"gender_ranking, finish, result_type, anonymous, alternate_id, local_time, division, "+
						"division_ranking, distance_type FROM result NATURAL JOIN person "+
						"WHERE event_year_id=? AND distance=? "+resultOrder+";",
					eventYearID,
					distance,
				)
			}
		} else {
			if limit > 0 {
				res, err = db.QueryContext(
					ctx,
					"SELECT bib, first, last, age, gender, age_group, distance, seconds, milliseconds, "+
						"chip_seconds, chip_milliseconds, segment, location, occurence, ranking, age_ranking, "+
						"gender_ranking, finish, result_type, anonymous, alternate_id, local_time, division, "+
						"division_ranking, distance_type FROM result r NATURAL JOIN person p "+
						"JOIN (SELECT bib AS mx_bib, event_year_id AS mx_event_year_id, segment AS mx_segment, MAX(seconds) as mx_seconds "+
						"FROM result NATURAL JOIN person GROUP BY bib, event_year_id, segment) b "+
						"ON b.mx_bib=p.bib AND b.mx_event_year_id=p.event_year_id "+
						"AND b.mx_segment=r.segment AND b.mx_seconds=r.seconds "+
						"WHERE event_year_id=? AND distance=? "+resultOrder+" LIMIT ? OFFSET ?;",
					eventYearID,
					distance,
					limit,
					page*limit,
				)
			} else {
				res, err = db.QueryContext(
					ctx,
					"SELECT bib, first, last, age, gender, age_group, distance, seconds, milliseconds, "+
						"chip_seconds, chip_milliseconds, segment, location, occurence, ranking, age_ranking, "+
						"gender_ranking, finish, result_type, anonymous, alternate_id, local_time, division, "+
						"division_ranking, distance_type FROM result r NATURAL JOIN person p "+
						"JOIN (SELECT bib AS mx_bib, event_year_id AS mx_event_year_id, segment AS mx_segment, MAX(seconds) as mx_seconds "+
						"FROM result NATURAL JOIN person GROUP BY bib, event_year_id, segment) b "+
						"ON b.mx_bib=p.bib AND b.mx_event_year_id=p.event_year_id "+
						"AND b.mx_segment=r.segment AND b.mx_seconds=r.seconds "+
						"WHERE event_year_id=? AND distance=? "+resultOrder+";",
					eventYearID,
					distance,
				)
			}
		}
	} else if rtype == All {
		if limit > 0 {
			res, err = db.QueryContext(
				ctx,
				"SELECT bib, first, last, age, gender, age_group, distance, seconds, milliseconds, "+
					"chip_seconds, chip_milliseconds, segment, location, occurence, ranking, age_ranking, "+
					"gender_ranking, finish, result_type, anonymous, alternate_id, local_time, division, "+
					"division_ranking, distance_type FROM result NATURAL JOIN person "+
					"WHERE event_year_id=? "+resultOrder+" LIMIT ? OFFSET ?;",
				eventYearID,
				limit,
				page*limit,
			)
		} else {
			res, err = db.QueryContext(
				ctx,
				"SELECT bib, first, last, age, gender, age_group, distance, seconds, milliseconds, "+
					"chip_seconds, chip_milliseconds, segment, location, occurence, ranking, age_ranking, "+
					"gender_ranking, finish, result_type, anonymous, alternate_id, local_time, division, "+
					"division_ranking, distance_type FROM result NATURAL JOIN person "+
					"WHERE event_year_id=? "+resultOrder+";",
				eventYearID,
			)
		}
	} else if rtype == Finish {
		if limit > 0 {
			res, err = db.QueryContext(
				ctx,
				"SELECT bib, first, last, age, gender, age_group, distance, seconds, milliseconds, "+
					"chip_seconds, chip_milliseconds, segment, location, occurence, ranking, age_ranking, "+
					"gender_ranking, finish, result_type, anonymous, alternate_id, local_time, division, "+
					"division_ranking, distance_type FROM result NATURAL JOIN person "+
					"WHERE finish=TRUE AND event_year_id=? "+resultOrder+" LIMIT ? OFFSET ?;",
				eventYearID,
				limit,
				page*limit,
			)
		} else {
			res, err = db.QueryContext(
				ctx,
				"SELECT bib, first, last, age, gender, age_group, distance, seconds, milliseconds, "+
					"chip_seconds, chip_milliseconds, segment, location, occurence, ranking, age_ranking, "+
					"gender_ranking, finish, result_type, anonymous, alternate_id, local_time, division, "+
					"division_ranking, distance_type FROM result NATURAL JOIN person "+
					"WHERE finish=TRUE AND event_year_id=? "+resultOrder+";",
				eventYearID,
			)
		}
	} else {
		if limit > 0 {
			res, err = db.QueryContext(
				ctx,
				"SELECT bib, first, last, age, gender, age_group, distance, seconds, milliseconds, "+
					"chip_seconds, chip_milliseconds, segment, location, occurence, ranking, age_ranking, "+
					"gender_ranking, finish, result_type, anonymous, alternate_id, local_time, division, "+
					"division_ranking, distance_type FROM result r NATURAL JOIN person p "+
					"JOIN (SELECT bib AS mx_bib, event_year_id AS mx_event_year_id, segment AS mx_segment, MAX(seconds) as mx_seconds "+
					"FROM result NATURAL JOIN person GROUP BY bib, event_year_id, segment) b "+
					"ON b.mx_bib=p.bib AND b.mx_event_year_id=p.event_year_id "+
					"AND b.mx_segment=r.segment AND b.mx_seconds=r.seconds "+
					"WHERE event_year_id=? "+resultOrder+" LIMIT ? OFFSET ?;",
				eventYearID,
				limit,
				page*limit,
			)
		} else {
			res, err = db.QueryContext(
				ctx,
				"SELECT bib, first, last, age, gender, age_group, distance, seconds, milliseconds, "+
					"chip_seconds, chip_milliseconds, segment, location, occurence, ranking, age_ranking, "+
					"gender_ranking, finish, result_type, anonymous, alternate_id, local_time, division, "+
					"division_ranking, distance_type FROM result r NATURAL JOIN person p "+
					"JOIN (SELECT bib AS mx_bib, event_year_id AS mx_event_year_id, segment AS mx_segment, MAX(seconds) as mx_seconds "+
					"FROM result NATURAL JOIN person GROUP BY bib, event_year_id, segment) b "+
					"ON b.mx_bib=p.bib AND b.mx_event_year_id=p.event_year_id "+
					"AND b.mx_segment=r.segment AND b.mx_seconds=r.seconds "+
					"WHERE event_year_id=? "+resultOrder+";",
				eventYearID,
			)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("error retrieving results: %v", err)
	}
	defer res.Close()
	var outResults []types.Result
	for res.Next() {
		var result types.Result
		var anonymous int
		err := res.Scan(
			&result.Bib,
			&result.First,
			&result.Last,
			&result.Age,
			&result.Gender,
			&result.AgeGroup,
			&result.Distance,
			&result.Seconds,
			&result.Milliseconds,
			&result.ChipSeconds,
			&result.ChipMilliseconds,
			&result.Segment,
			&result.Location,
			&result.Occurence,
			&result.Ranking,
			&result.AgeRanking,
			&result.GenderRanking,
			&result.Finish,
			&result.Type,
			&anonymous,
			&result.PersonId,
			&result.LocalTime,
			&result.Division,
			&result.DivisionRanking,
			&result.DistanceType,
		)
		result.Anonymous = anonymous != 0
		if err != nil {
			return nil, fmt.Errorf("error getting result: %v", err)
		}
		outResults = append(outResults, result)
	}
	// a read that was cut short looks like it's done
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("error reading results: %v", err)
	}
	return outResults, nil
}

// GetResults Gets results for an event year.
func (m *MySQL) GetResults(eventYearID int64, limit, page int) ([]types.Result, error) {
	return m.getResultsInternal(eventYearID, nil, All, "", limit, page)
}

// GetLastResults Gets the last result for a bib in an event year.
func (m *MySQL) GetLastResults(eventYearID int64, limit, page int) ([]types.Result, error) {
	return m.getResultsInternal(eventYearID, nil, Last, "", limit, page)
}

// GetDistanceResults Gets the distance results (last only) for a distance.
func (m *MySQL) GetDistanceResults(eventYearID int64, distance string, limit, page int) ([]types.Result, error) {
	return m.getResultsInternal(eventYearID, nil, Last, distance, limit, page)
}

// GetDistanceResults Gets the distance results (last only) for a distance.
func (m *MySQL) GetAllDistanceResults(eventYearID int64, distance string, limit, page int) ([]types.Result, error) {
	return m.getResultsInternal(eventYearID, nil, All, distance, limit, page)
}

// GetFinishResults Gets the finish results for an entire event (empty distance) or just a distance.
func (m *MySQL) GetFinishResults(eventYearID int64, distance string, limit, page int) ([]types.Result, error) {
	return m.getResultsInternal(eventYearID, nil, Finish, distance, limit, page)
}

// GetBibResults Gets results for an event year of a specific individual specified by their bib.
func (m *MySQL) GetBibResults(eventYearID int64, bib string) ([]types.Result, error) {
	return m.getResultsInternal(eventYearID, &bib, All, "", 0, 0)
}

// DeleteResults Deletes results from the database.
func (m *MySQL) DeleteResults(eventYearID int64, results []types.Result) (int64, error) {
	db, err := m.GetDB()
	if err != nil {
		return 0, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	tx, err := db.Begin()
	if err != nil {
		return 0, fmt.Errorf("unable to begin transaction to delete results: %v", err)
	}
	// does nothing once the transaction is committed; otherwise frees its connection
	defer tx.Rollback()
	stmt, err := tx.PrepareContext(
		ctx,
		"DELETE r FROM result AS r WHERE location=? AND occurence=? AND EXISTS (SELECT * FROM person AS p WHERE event_year_id=? AND bib=? AND p.person_id=r.person_id);",
	)
	if err != nil {
		return 0, fmt.Errorf("unable to get prepared statement for result deletion: %v", err)
	}
	defer stmt.Close()
	for _, result := range results {
		_, err := stmt.ExecContext(
			ctx,
			result.Location,
			result.Occurence,
			eventYearID,
			result.Bib,
		)
		if err != nil {
			tx.Rollback()
			return 0, fmt.Errorf("error executing prepared delete statement: %v", err)
		}
	}
	err = tx.Commit()
	if err != nil {
		tx.Rollback()
		return 0, fmt.Errorf("error committing transaction: %v", err)
	}
	return int64(len(results)), nil
}

// DeleteDistanceResults Deletes results for an Event Distance from the database.
func (m *MySQL) DeleteDistanceResults(eventYearID int64, distance string) (int64, error) {
	db, err := m.GetDB()
	if err != nil {
		return 0, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	tx, err := db.Begin()
	if err != nil {
		return 0, fmt.Errorf("unable to start transaction: %v", err)
	}
	// does nothing once the transaction is committed; otherwise frees its connection
	defer tx.Rollback()
	res, err := tx.ExecContext(
		ctx,
		"DELETE r FROM result AS r WHERE EXISTS (SELECT * FROM person AS p WHERE p.event_year_id=? AND p.distance=? AND p.person_id=r.person_id);",
		eventYearID,
		distance,
	)
	if err != nil {
		tx.Rollback()
		return 0, fmt.Errorf("unable to delete results for event year & distance: %v", err)
	}
	count, err := res.RowsAffected()
	if err != nil {
		tx.Rollback()
		return 0, fmt.Errorf("error fetching rows affected from event year & distance results deletion: %v", err)
	}
	_, err = tx.ExecContext(
		ctx,
		"DELETE FROM person WHERE event_year_id=? AND distance=?;",
		eventYearID,
		distance,
	)
	if err != nil {
		tx.Rollback()
		return 0, fmt.Errorf("unable to delete persons for event year & distance: %v", err)
	}
	err = tx.Commit()
	if err != nil {
		return 0, fmt.Errorf("unable to commit transaction: %v", err)
	}
	return count, nil
}

// DeleteEventResults Deletes results for an event year.
func (m *MySQL) DeleteEventResults(eventYearID int64) (int64, error) {
	db, err := m.GetDB()
	if err != nil {
		return 0, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	tx, err := db.Begin()
	if err != nil {
		return 0, fmt.Errorf("unable to start transaction: %v", err)
	}
	// does nothing once the transaction is committed; otherwise frees its connection
	defer tx.Rollback()
	res, err := tx.ExecContext(
		ctx,
		"DELETE r FROM result AS r WHERE EXISTS (SELECT * FROM person AS p WHERE p.event_year_id=? AND p.person_id=r.person_id);",
		eventYearID,
	)
	if err != nil {
		tx.Rollback()
		return 0, fmt.Errorf("unable to delete results for event year: %v", err)
	}
	count, err := res.RowsAffected()
	if err != nil {
		tx.Rollback()
		return 0, fmt.Errorf("error fetching rows affected from event year results deletion: %v", err)
	}
	_, err = tx.ExecContext(
		ctx,
		"DELETE FROM person WHERE event_year_id=?;",
		eventYearID,
	)
	if err != nil {
		tx.Rollback()
		return 0, fmt.Errorf("unable to delete persons for event year: %v", err)
	}
	err = tx.Commit()
	if err != nil {
		tx.Rollback()
		return 0, fmt.Errorf("error committing transaction: %v", err)
	}
	return count, nil
}

// AddResults Adds results to the database. (Also updates.)
func (m *MySQL) AddResults(eventYearID int64, results []types.Result) ([]types.Result, error) {
	db, err := m.GetDB()
	if err != nil {
		return nil, err
	}
	tx, err := db.Begin()
	if err != nil {
		return nil, fmt.Errorf("unable to start transaction: %v", err)
	}
	// does nothing once the transaction is committed; otherwise frees its connection
	defer tx.Rollback()
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*15)
	defer cancelfunc()
	personstmt, err := tx.PrepareContext(
		ctx,
		"INSERT INTO person("+
			"event_year_id, "+
			"bib, "+
			"first, "+
			"last, "+
			"age, "+
			"gender, "+
			"age_group, "+
			"distance, "+
			"anonymous, "+
			"alternate_id, "+
			"division"+
			")"+
			" VALUES (?,?,?,?,?,?,?,?,?,?,?) "+
			"ON DUPLICATE KEY UPDATE "+
			"bib=VALUES(bib), "+
			"first=VALUES(first), "+
			"last=VALUES(last), "+
			"age=VALUES(age), "+
			"gender=VALUES(gender), "+
			"age_group=VALUES(age_group), "+
			"distance=VALUES(distance), "+
			"anonymous=VALUES(anonymous), "+
			"alternate_id=VALUES(alternate_id), "+
			"division=VALUES(division)"+
			";",
	)
	if err != nil {
		return nil, fmt.Errorf("unable to prepare statement for person add: %v", err)
	}
	defer personstmt.Close()
	stmt, err := tx.PrepareContext(
		ctx,
		"INSERT INTO result("+
			"person_id, "+
			"seconds, "+
			"milliseconds, "+
			"chip_seconds, "+
			"chip_milliseconds, "+
			"segment, "+
			"location, "+
			"occurence, "+
			"ranking, "+
			"age_ranking, "+
			"gender_ranking, "+
			"finish, "+
			"result_type, "+
			"local_time, "+
			"division_ranking, "+
			"distance_type"+
			") "+
			" VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?) "+
			"ON DUPLICATE KEY UPDATE "+
			"seconds=VALUES(seconds), "+
			"milliseconds=VALUES(milliseconds), "+
			"chip_seconds=VALUES(chip_seconds), "+
			"chip_milliseconds=VALUES(chip_milliseconds), "+
			"segment=VALUES(segment), "+
			"ranking=VALUES(ranking), "+
			"age_ranking=VALUES(age_ranking), "+
			"gender_ranking=VALUES(gender_ranking), "+
			"finish=VALUES(finish), "+
			"result_type=VALUES(result_type), "+
			"local_time=VALUES(local_time), "+
			"division_ranking=VALUES(division_ranking), "+
			"distance_type=VALUES(distance_type)"+
			";",
	)
	if err != nil {
		return nil, fmt.Errorf("unable to prepare statement for result add: %v", err)
	}
	defer stmt.Close()
	// Get person ids from the database. Bibs can change hands or be shared, but a person's alternate id is always theirs.
	personMap := make(map[string]int64)
	res, err := tx.QueryContext(
		ctx,
		"SELECT person_id, alternate_id FROM person WHERE event_year_id=?;",
		eventYearID,
	)
	if err != nil {
		return nil, fmt.Errorf("error querying database for person ids: %v", err)
	}
	defer res.Close()
	for res.Next() {
		var id int64
		var alternateId string
		err = res.Scan(
			&id,
			&alternateId,
		)
		if err != nil {
			return nil, fmt.Errorf("error retrieving person ids: %v", err)
		}
		personMap[alternateId] = id
	}
	// a read that was cut short looks like it's done
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("error reading person ids: %v", err)
	}
	// Add people to the database and get their ids.
	var outResults []types.Result
	for _, result := range results {
		res, err := personstmt.ExecContext(
			ctx,
			eventYearID,
			result.Bib,
			result.First,
			result.Last,
			result.Age,
			result.Gender,
			result.AgeGroup,
			result.Distance,
			result.AnonyInt(),
			result.PersonId,
			result.Division,
		)
		if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("error adding person to database: %v", err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("error adding person to database: %v", err)
		}
		if known, ok := personMap[result.PersonId]; ok {
			id = known
		} else if id > 0 {
			personMap[result.PersonId] = id
		}
		_, err = stmt.ExecContext(
			ctx,
			id,
			result.Seconds,
			result.Milliseconds,
			result.ChipSeconds,
			result.ChipMilliseconds,
			result.Segment,
			result.Location,
			result.Occurence,
			result.Ranking,
			result.AgeRanking,
			result.GenderRanking,
			result.Finish,
			result.Type,
			result.LocalTime,
			result.DivisionRanking,
			result.DistanceType,
		)
		if err != nil {
			tx.Rollback()
			return outResults, fmt.Errorf("error adding result to database: %v", err)
		}
		outResults = append(outResults, result)
	}
	err = tx.Commit()
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("unable to commit transaction: %v", err)
	}
	return outResults, nil
}

