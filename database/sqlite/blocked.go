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
	"context"
	"fmt"
	"time"
)

// AddBlockedPhone adds a phone number to the blocked phone numbers list
func (s *SQLite) AddBlockedPhone(phone string) error {
	db, err := s.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.ExecContext(
		ctx,
		"INSERT INTO banned_phones(banned_phone) VALUES (?) ON CONFLICT DO NOTHING;",
		phone,
	)
	if err != nil {
		return fmt.Errorf("error adding blocked phone: %v", err)
	}
	_, err = res.RowsAffected()
	if err != nil {
		return fmt.Errorf("unable to determine number of rows on add blocked phone: %v", err)
	}
	return nil
}

// AddBlockedPhones adds one or more phone numbers to the blocked phone numbers list
func (s *SQLite) AddBlockedPhones(phones []string) error {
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
		"INSERT INTO banned_phones(banned_phone) VALUES (?) ON CONFLICT DO NOTHING;",
	)
	if err != nil {
		return fmt.Errorf("unable to prepare statement for multiple blocked phone adds: %v", err)
	}
	defer stmt.Close()
	for _, phone := range phones {
		_, err := stmt.ExecContext(
			ctx,
			phone,
		)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("error adding blocked phone: %v", err)
		}
	}
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("error committing transaction: %v", err)
	}
	return nil
}

// GetBlockedPhones gets the blocked phone numbers list
func (s *SQLite) GetBlockedPhones() ([]string, error) {
	db, err := s.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.QueryContext(
		ctx,
		"SELECT * FROM banned_phones;",
	)
	if err != nil {
		return nil, fmt.Errorf("unable to query for blocked phone numbers: %v", err)
	}
	defer res.Close()
	var phones []string
	for res.Next() {
		var phone string
		err := res.Scan(&phone)
		if err != nil {
			return nil, fmt.Errorf("unable to pull phone number: %v", err)
		}
		phones = append(phones, phone)
	}
	// a read that was cut short looks like it's done
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("error reading blocked phone numbers: %v", err)
	}
	return phones, nil
}

// UnblockPhone removes a phone number from the blocked phone numbers list
func (s *SQLite) UnblockPhone(phone string) error {
	db, err := s.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.ExecContext(
		ctx,
		"DELETE FROM banned_phones WHERE banned_phone=?;",
		phone,
	)
	if err != nil {
		return fmt.Errorf("error unblocking phone number: %v", err)
	}
	_, err = res.RowsAffected()
	if err != nil {
		return fmt.Errorf("error determining number of rows on unblock phone: %v", err)
	}
	return nil
}

// AddBlockedEmail adds an email address to the blocked emails list. It returns true if the email
// wasn't on the list already.
func (s *SQLite) AddBlockedEmail(email string) (bool, error) {
	db, err := s.GetDB()
	if err != nil {
		return false, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.ExecContext(
		ctx,
		"INSERT INTO banned_emails(banned_email) VALUES (?) ON CONFLICT DO NOTHING;",
		email,
	)
	if err != nil {
		return false, fmt.Errorf("error adding blocked email: %v", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("unable to determine number of rows on add blocked email: %v", err)
	}
	return rows == 1, nil
}

// AddBlockedEmails adds one or more email addresses to the blocked emails list
func (s *SQLite) AddBlockedEmails(emails []string) error {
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
		"INSERT INTO banned_emails(banned_email) VALUES (?) ON CONFLICT DO NOTHING;",
	)
	if err != nil {
		return fmt.Errorf("unable to prepare statement for multiple blocked email adds: %v", err)
	}
	defer stmt.Close()
	for _, email := range emails {
		_, err := stmt.ExecContext(
			ctx,
			email,
		)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("error adding blocked email: %v", err)
		}
	}
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("error committing transaction: %v", err)
	}
	return nil
}

// GetBlockedEmails gets the blocked phone emails list
func (s *SQLite) GetBlockedEmails() ([]string, error) {
	db, err := s.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.QueryContext(
		ctx,
		"SELECT * FROM banned_emails;",
	)
	if err != nil {
		return nil, fmt.Errorf("unable to query for blocked emails: %v", err)
	}
	defer res.Close()
	var emails []string
	for res.Next() {
		var email string
		err := res.Scan(&email)
		if err != nil {
			return nil, fmt.Errorf("unable to pull email: %v", err)
		}
		emails = append(emails, email)
	}
	// a read that was cut short looks like it's done
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("error reading blocked emails: %v", err)
	}
	return emails, nil
}

// UnblockEmail removes an email address from the blocked blocked emails list
func (s *SQLite) UnblockEmail(email string) error {
	db, err := s.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.ExecContext(
		ctx,
		"DELETE FROM banned_emails WHERE banned_email=?;",
		email,
	)
	if err != nil {
		return fmt.Errorf("error unblocking email: %v", err)
	}
	_, err = res.RowsAffected()
	if err != nil {
		return fmt.Errorf("error determining number of rows on unblock email: %v", err)
	}
	return nil
}

