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
	"errors"
	"fmt"
	"time"
)

func (m *MySQL) AddParticipants(eventYearID int64, participants []types.Participant) ([]types.Participant, error) {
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
	participantstmt, err := tx.PrepareContext(
		ctx,
		"INSERT INTO participant("+
			"event_year_id, "+
			"bib, "+
			"first, "+
			"last, "+
			"birthdate, "+
			"gender, "+
			"age_group, "+
			"distance, "+
			"anonymous, "+
			"alternate_id, "+
			"apparel, "+
			"sms_enabled, "+
			"mobile, "+
			"updated_at, "+
			"duplicate_bib, "+
			"checked_in"+
			") VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?) "+
			"ON DUPLICATE KEY UPDATE "+
			"first=VALUES(first), "+
			"last=VALUES(last), "+
			"birthdate=VALUES(birthdate), "+
			"gender=VALUES(gender), "+
			"age_group=VALUES(age_group), "+
			"distance=VALUES(distance), "+
			"anonymous=VALUES(anonymous), "+
			"alternate_id=VALUES(alternate_id), "+
			"apparel=VALUES(apparel), "+
			"sms_enabled=VALUES(sms_enabled), "+
			"mobile=VALUES(mobile), "+
			"updated_at=VALUES(updated_at), "+
			"duplicate_bib=VALUES(duplicate_bib), "+
			"checked_in=GREATEST(checked_in, VALUES(checked_in))"+
			";",
	)
	if err != nil {
		return nil, fmt.Errorf("error preparing statement for adding participants: %v", err)
	}
	for _, participant := range participants {
		_, err = participantstmt.ExecContext(
			ctx,
			eventYearID,
			participant.Bib,
			participant.First,
			participant.Last,
			participant.Birthdate,
			participant.Gender,
			participant.AgeGroup,
			participant.Distance,
			participant.AnonyInt(),
			participant.AlternateId,
			participant.Apparel,
			participant.SMSInt(),
			participant.Mobile,
			participant.UpdatedAt,
			participant.DuplicateInt(),
			participant.CheckedInInt(),
		)
		if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("error adding participant to database: %v", err)
		}
	}
	// get a list of all the bibs and participants for the event year
	altMap := make(map[string]int64)
	res, err := tx.QueryContext(
		ctx,
		"SELECT participant_id, alternate_id FROM participant WHERE event_year_id=?;",
		eventYearID,
	)
	if err != nil {
		return nil, fmt.Errorf("error querying database for participant ids: %v", err)
	}
	defer res.Close()
	for res.Next() {
		var id int64
		var altId string
		err = res.Scan(
			&id,
			&altId,
		)
		if err != nil {
			return nil, fmt.Errorf("error retrieving participant ids: %v", err)
		}
		altMap[altId] = id
	}
	// a read that was cut short looks like it's done
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("error reading participant ids: %v", err)
	}
	output := make([]types.Participant, 0)
	for _, participant := range participants {
		if id, ok := altMap[participant.AlternateId]; ok {
			output = append(output, types.Participant{
				Identifier:  id,
				Bib:         participant.Bib,
				First:       participant.First,
				Last:        participant.Last,
				Birthdate:   participant.Birthdate,
				Gender:      participant.Gender,
				AgeGroup:    participant.AgeGroup,
				Distance:    participant.Distance,
				Anonymous:   participant.Anonymous,
				AlternateId: participant.AlternateId,
				Apparel:     participant.Apparel,
				SMSEnabled:  participant.SMSEnabled,
				Mobile:      participant.Mobile,
				UpdatedAt:   participant.UpdatedAt,
				Duplicate:   participant.Duplicate,
				CheckedIn:   participant.CheckedIn,
			})
		} else {
			tx.Rollback()
			return nil, fmt.Errorf("participant not found after add: %v", err)
		}
	}
	err = tx.Commit()
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("error committing transaction: %v", err)
	}
	return output, nil
}

func (m *MySQL) GetParticipants(eventYearID int64, limit, page int, updated_after *int64) ([]types.Participant, error) {
	db, err := m.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	var (
		res *sql.Rows
	)
	if limit > 0 {
		if updated_after != nil && *updated_after >= 0 {
			res, err = db.QueryContext(
				ctx,
				"SELECT participant_id, bib, first, last, birthdate, gender, age_group, distance, anonymous, alternate_id, apparel, sms_enabled, mobile, updated_at, duplicate_bib, checked_in "+
					"FROM participant WHERE event_year_id=? AND updated_at >=? ORDER BY distance ASC, last ASC, first ASC, participant_id ASC LIMIT ? OFFSET ?;",
				eventYearID,
				*updated_after,
				limit,
				page*limit,
			)
		} else {
			res, err = db.QueryContext(
				ctx,
				"SELECT participant_id, bib, first, last, birthdate, gender, age_group, distance, anonymous, alternate_id, apparel, sms_enabled, mobile, updated_at, duplicate_bib, checked_in "+
					"FROM participant WHERE event_year_id=? ORDER BY distance ASC, last ASC, first ASC, participant_id ASC LIMIT ? OFFSET ?;",
				eventYearID,
				limit,
				page*limit,
			)
		}
	} else {
		if updated_after != nil && *updated_after >= 0 {
			res, err = db.QueryContext(
				ctx,
				"SELECT participant_id, bib, first, last, birthdate, gender, age_group, distance, anonymous, alternate_id, apparel, sms_enabled, mobile, updated_at, duplicate_bib, checked_in "+
					"FROM participant WHERE event_year_id=? AND updated_at >=?;",
				eventYearID,
				*updated_after,
			)
		} else {
			res, err = db.QueryContext(
				ctx,
				"SELECT participant_id, bib, first, last, birthdate, gender, age_group, distance, anonymous, alternate_id, apparel, sms_enabled, mobile, updated_at, duplicate_bib, checked_in "+
					"FROM participant WHERE event_year_id=?;",
				eventYearID,
			)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("error retrieving participants: %v", err)
	}
	defer res.Close()
	output := make([]types.Participant, 0)
	for res.Next() {
		var participant types.Participant
		var anonymous int
		var sms int
		var duplicate int
		var checkedIn int
		err := res.Scan(
			&participant.Identifier,
			&participant.Bib,
			&participant.First,
			&participant.Last,
			&participant.Birthdate,
			&participant.Gender,
			&participant.AgeGroup,
			&participant.Distance,
			&anonymous,
			&participant.AlternateId,
			&participant.Apparel,
			&sms,
			&participant.Mobile,
			&participant.UpdatedAt,
			&duplicate,
			&checkedIn,
		)
		participant.Anonymous = anonymous != 0
		participant.Duplicate = duplicate != 0
		participant.CheckedIn = checkedIn != 0
		participant.SMSEnabled = sms != 0
		if err != nil {
			return nil, fmt.Errorf("error getting participant: %v", err)
		}
		output = append(output, participant)
	}
	// a read that was cut short looks like it's done
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("error reading participants: %v", err)
	}
	return output, nil
}

func (m *MySQL) DeleteParticipants(eventYearID int64, alternateIds []string) (int64, error) {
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
	var count int64
	if len(alternateIds) > 0 {
		count = 0
		for _, altId := range alternateIds {
			res, err := tx.ExecContext(
				ctx,
				"DELETE FROM participant WHERE event_year_id=? AND alternate_id=?;",
				eventYearID,
				altId,
			)
			if err != nil {
				tx.Rollback()
				return 0, fmt.Errorf("error deleting participant: %v", err)
			}
			affected, err := res.RowsAffected()
			if err != nil {
				tx.Rollback()
				return 0, fmt.Errorf("error fetching rows affected from participant deletion: %v", err)
			}
			count += affected
		}
	} else {
		res, err := tx.ExecContext(
			ctx,
			"DELETE FROM participant WHERE event_year_id=?;",
			eventYearID,
		)
		if err != nil {
			tx.Rollback()
			return 0, fmt.Errorf("error deleting participants: %v", err)
		}
		count, err = res.RowsAffected()
		if err != nil {
			tx.Rollback()
			return 0, fmt.Errorf("error fetching rows affected from participants deletion: %v", err)
		}
	}
	err = tx.Commit()
	if err != nil {
		tx.Rollback()
		return 0, fmt.Errorf("error committing transaction: %v", err)
	}
	return count, nil
}

func (m *MySQL) UpdateParticipant(eventYearID int64, participant types.Participant) (*types.Participant, error) {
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
	_, err = tx.ExecContext(
		ctx,
		"UPDATE participant SET "+
			"bib=?, "+
			"first=?, "+
			"last=?, "+
			"birthdate=?, "+
			"gender=?, "+
			"age_group=?, "+
			"distance=?, "+
			"anonymous=?, "+
			"apparel=?, "+
			"sms_enabled=?, "+
			"mobile=?, "+
			"updated_at=?, "+
			"duplicate_bib=?, "+
			"checked_in=GREATEST(checked_in, ?) "+
			"WHERE event_year_id=? AND alternate_id=?;",
		participant.Bib,
		participant.First,
		participant.Last,
		participant.Birthdate,
		participant.Gender,
		participant.AgeGroup,
		participant.Distance,
		participant.AnonyInt(),
		participant.Apparel,
		participant.SMSInt(),
		participant.Mobile,
		participant.UpdatedAt,
		participant.DuplicateInt(),
		participant.CheckedInInt(),
		eventYearID,
		participant.AlternateId,
	)
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("error adding participant to database: %v", err)
	}
	res, err := tx.QueryContext(
		ctx,
		"SELECT participant_id, checked_in FROM participant WHERE event_year_id=? AND alternate_id=?;",
		eventYearID,
		participant.AlternateId,
	)
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("error retrieving participant_id: %v", err)
	}
	defer res.Close()
	output := types.Participant{
		Bib:         participant.Bib,
		First:       participant.First,
		Last:        participant.Last,
		Birthdate:   participant.Birthdate,
		Gender:      participant.Gender,
		AgeGroup:    participant.AgeGroup,
		Distance:    participant.Distance,
		Anonymous:   participant.Anonymous,
		AlternateId: participant.AlternateId,
		SMSEnabled:  participant.SMSEnabled,
		Apparel:     participant.Apparel,
		Mobile:      participant.Mobile,
		UpdatedAt:   participant.UpdatedAt,
		Duplicate:   participant.Duplicate,
		CheckedIn:   participant.CheckedIn,
	}
	if res.Next() {
		var checkedIn int
		res.Scan(
			&output.Identifier,
			&checkedIn,
		)
		// what was saved, since an update can't take back a check-in
		output.CheckedIn = checkedIn != 0
	} else {
		// a read that was cut short looks like there isn't one
		if err := res.Err(); err != nil {
			return nil, fmt.Errorf("error reading participant_id: %v", err)
		}
		tx.Rollback()
		return nil, fmt.Errorf("participant not found after add: %v", err)
	}
	err = tx.Commit()
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("error committing transaction: %v", err)
	}
	return &output, nil
}

func (m *MySQL) UpdateParticipants(eventYearID int64, participants []types.Participant) ([]types.Participant, error) {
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
	output := make([]types.Participant, 0)
	for _, participant := range participants {
		_, err = tx.ExecContext(
			ctx,
			"UPDATE participant SET "+
				"bib=?, "+
				"first=?, "+
				"last=?, "+
				"birthdate=?, "+
				"gender=?, "+
				"age_group=?, "+
				"distance=?, "+
				"anonymous=?, "+
				"apparel=?, "+
				"sms_enabled=?, "+
				"mobile=?, "+
				"updated_at=?, "+
				"duplicate_bib=?, "+
				"checked_in=GREATEST(checked_in, ?) "+
				"WHERE event_year_id=? AND alternate_id=?;",
			participant.Bib,
			participant.First,
			participant.Last,
			participant.Birthdate,
			participant.Gender,
			participant.AgeGroup,
			participant.Distance,
			participant.AnonyInt(),
			participant.Apparel,
			participant.SMSInt(),
			participant.Mobile,
			participant.UpdatedAt,
			participant.DuplicateInt(),
			participant.CheckedInInt(),
			eventYearID,
			participant.AlternateId,
		)
		if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("error adding participant to database: %v", err)
		}
		tmp := types.Participant{
			Bib:         participant.Bib,
			First:       participant.First,
			Last:        participant.Last,
			Birthdate:   participant.Birthdate,
			Gender:      participant.Gender,
			AgeGroup:    participant.AgeGroup,
			Distance:    participant.Distance,
			Anonymous:   participant.Anonymous,
			AlternateId: participant.AlternateId,
			SMSEnabled:  participant.SMSEnabled,
			Apparel:     participant.Apparel,
			Mobile:      participant.Mobile,
			UpdatedAt:   participant.UpdatedAt,
			Duplicate:   participant.Duplicate,
			CheckedIn:   participant.CheckedIn,
		}
		// QueryRowContext closes its rows once scanned, so they aren't left open on the
		// transaction's connection while the next participant is updated.
		var checkedIn int
		err = tx.QueryRowContext(
			ctx,
			"SELECT participant_id, checked_in FROM participant WHERE event_year_id=? AND alternate_id=?;",
			eventYearID,
			participant.AlternateId,
		).Scan(&tmp.Identifier, &checkedIn)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("participant not found after add: %v", participant.AlternateId)
		}
		if err != nil {
			return nil, fmt.Errorf("error retrieving participant_id: %v", err)
		}
		// what was saved, since an update can't take back a check-in
		tmp.CheckedIn = checkedIn != 0
		output = append(output, tmp)
	}
	err = tx.Commit()
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("error committing transaction: %v", err)
	}
	return output, nil
}

