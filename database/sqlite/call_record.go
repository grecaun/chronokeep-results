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

// GetAccountCallRecords Gets all api call records for a specific account.
func (s *SQLite) GetAccountCallRecords(account int64) ([]types.CallRecord, error) {
	db, err := s.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.QueryContext(
		ctx,
		"SELECT account_id, time, count FROM call_record WHERE account_id=?;",
		account,
	)
	if err != nil {
		return nil, fmt.Errorf("unable to query for account call records: %v", err)
	}
	defer res.Close()
	var records []types.CallRecord
	for res.Next() {
		var record types.CallRecord
		err := res.Scan(
			&record.AccountIdentifier,
			&record.DateTime,
			&record.Count,
		)
		if err != nil {
			return nil, fmt.Errorf("unable to pull record information: %v", err)
		}
		records = append(records, record)
	}
	// a read that was cut short looks like it's done
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("error reading account call records: %v", err)
	}
	return records, nil
}

// GetCallRecord Checks the database for a specific call record.
func (s *SQLite) GetCallRecord(account int64, inTime int64) (*types.CallRecord, error) {
	db, err := s.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.QueryContext(
		ctx,
		"SELECT account_id, time, count FROM call_record WHERE account_id=? AND time=?;",
		account,
		inTime,
	)
	if err != nil {
		return nil, fmt.Errorf("unable to query for specific call record: %v", err)
	}
	defer res.Close()
	var record types.CallRecord
	if res.Next() {
		err = res.Scan(
			&record.AccountIdentifier,
			&record.DateTime,
			&record.Count,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting call record information: %v", err)
		}
	} else {
		// a read that was cut short looks like there isn't one
		if err := res.Err(); err != nil {
			return nil, fmt.Errorf("error reading specific call record: %v", err)
		}
		return nil, nil
	}
	return &record, nil
}

// AddCallRecord Add a call record to the database.
func (s *SQLite) AddCallRecord(record types.CallRecord) error {
	db, err := s.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.ExecContext(
		ctx,
		"INSERT INTO call_record(account_id, time, count) VALUES (?, ?, ?) ON CONFLICT (account_id, time) DO UPDATE SET count=?;",
		record.AccountIdentifier,
		record.DateTime,
		record.Count,
		record.Count,
	)
	if err != nil {
		return fmt.Errorf("error adding call record: %v", err)
	}
	_, err = res.LastInsertId()
	if err != nil {
		return fmt.Errorf("unable to determine ID for call record input: %v", err)
	}
	return nil
}

// AddCallRecords Add multiple call records to the database.
func (s *SQLite) AddCallRecords(records []types.CallRecord) error {
	db, err := s.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("unable to start transaction: %v", err)
	}
	// does nothing once the transaction is committed; otherwise frees its connection
	defer tx.Rollback()
	stmt, err := tx.PrepareContext(
		ctx,
		"INSERT INTO call_record(account_id, time, count) VALUES (?,  ?, ?) ON CONFLICT (account_id, time) DO UPDATE SET count=?;",
	)
	if err != nil {
		return fmt.Errorf("unable to prepare statement for multiple call record inserts: %v", err)
	}
	defer stmt.Close()
	for _, record := range records {
		_, err := stmt.ExecContext(
			ctx,
			record.AccountIdentifier,
			record.DateTime,
			record.Count,
			record.Count,
		)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("error adding call record to database: %v", err)
		}
	}
	err = tx.Commit()
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("error committing transaction: %v", err)
	}
	return nil
}

/*
func (s *SQLite) deleteCallRecords() (int64, error) {
	db, err := s.GetDB()
	if err != nil {
		return 0, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.ExecContext(
		ctx,
		"DELETE FROM call_records;",
	)
	if err != nil {
		return 0, fmt.Errorf("error deleting all call records: %v", err)
	}
	count, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("unable to determine the rows deleted: %v", err)
	}
	return count, nil
}

func (s *SQLite) deleteCallRecord(record types.CallRecord) (int64, error) {
	db, err := s.GetDB()
	if err != nil {
		return 0, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.ExecContext(
		ctx,
		"DELETE FROM call_records WHERE account_id=? AND time=?;",
		record.AccountIdentifier,
		record.DateTime,
	)
	if err != nil {
		return 0, fmt.Errorf("error deleting all call records: %v", err)
	}
	count, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("unable to determine the rows deleted: %v", err)
	}
	return count, nil
}
*/

