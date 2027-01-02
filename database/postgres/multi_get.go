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

	"github.com/jackc/pgx/v5"
)

// GetAccountAndEvent Gets an event and its corresponding account.
func (p *Postgres) GetAccountAndEvent(slug string) (*types.MultiGet, error) {
	db, err := p.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.Query(
		ctx,
		"SELECT "+
			"account_id, account_name, account_email, account_type, COALESCE(account_auth_id, 0), "+
			"event_id, event_name, slug, website, image, contact_email, access_restricted, event_type, cert_name "+
			"FROM account NATURAL JOIN event WHERE account_deleted=FALSE AND event_deleted=FALSE and slug=$1",
		slug,
	)
	if err != nil {
		res.Close()
		return nil, fmt.Errorf("error getting account and event from database: %v", err)
	}
	defer res.Close()
	if res.Next() {
		outVal := types.MultiGet{
			Account: &types.Account{},
			Event:   &types.Event{},
		}
		err := res.Scan(
			&outVal.Account.Identifier,
			&outVal.Account.Name,
			&outVal.Account.Email,
			&outVal.Account.Type,
			&outVal.Account.AuthIdentifier,
			&outVal.Event.Identifier,
			&outVal.Event.Name,
			&outVal.Event.Slug,
			&outVal.Event.Website,
			&outVal.Event.Image,
			&outVal.Event.ContactEmail,
			&outVal.Event.AccessRestricted,
			&outVal.Event.Type,
			&outVal.Event.CertificateName,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting values for account and event: %v", err)
		}
		outVal.Event.AccountIdentifier = outVal.Account.Identifier
		return &outVal, nil
	}
	// a read that was cut short looks like there isn't one
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("error reading account and event from database: %v", err)
	}
	return nil, nil
}

// GetAccountEventAndYear Gets an eventyear and its corresponding event and account.
func (p *Postgres) GetAccountEventAndYear(slug, year string) (*types.MultiGet, error) {
	db, err := p.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	var res pgx.Rows
	if year == "" {
		res, err = db.Query(
			ctx,
			"SELECT "+
				"account_id, account_name, account_email, account_type, COALESCE(account_auth_id, 0), "+
				"event_id, event_name, slug, website, image, contact_email, access_restricted, event_type, "+
				"event_year_id, year, date_time, days_allowed, cert_name, ranking_type, time_zone "+
				"FROM account NATURAL JOIN event NATURAL JOIN event_year y INNER JOIN "+
				"(SELECT event_id AS e_id, MAX(date_time) AS d_time FROM event_year WHERE year_deleted=FALSE GROUP BY e_id) AS g ON g.e_id=y.event_id AND g.d_time=y.date_time "+
				"WHERE account_deleted=FALSE AND event_deleted=FALSE AND year_deleted=FALSE AND slug=$1",
			slug,
		)
	} else {
		res, err = db.Query(
			ctx,
			"SELECT "+
				"account_id, account_name, account_email, account_type, COALESCE(account_auth_id, 0), "+
				"event_id, event_name, slug, website, image, contact_email, access_restricted, event_type, "+
				"event_year_id, year, date_time, days_allowed, cert_name, ranking_type, time_zone "+
				"FROM account NATURAL JOIN event NATURAL JOIN event_year WHERE account_deleted=FALSE AND event_deleted=FALSE AND year_deleted=FALSE AND slug=$1 AND year=$2",
			slug,
			year,
		)
	}
	if err != nil {
		res.Close()
		return nil, fmt.Errorf("error getting account and event from database: %v", err)
	}
	defer res.Close()
	if res.Next() {
		outVal := types.MultiGet{
			Account:   &types.Account{},
			Event:     &types.Event{},
			EventYear: &types.EventYear{},
		}
		err := res.Scan(
			&outVal.Account.Identifier,
			&outVal.Account.Name,
			&outVal.Account.Email,
			&outVal.Account.Type,
			&outVal.Account.AuthIdentifier,
			&outVal.Event.Identifier,
			&outVal.Event.Name,
			&outVal.Event.Slug,
			&outVal.Event.Website,
			&outVal.Event.Image,
			&outVal.Event.ContactEmail,
			&outVal.Event.AccessRestricted,
			&outVal.Event.Type,
			&outVal.EventYear.Identifier,
			&outVal.EventYear.Year,
			&outVal.EventYear.DateTime,
			&outVal.EventYear.DaysAllowed,
			&outVal.Event.CertificateName,
			&outVal.EventYear.RankingType,
			&outVal.EventYear.TimeZone,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting values for account and event: %v", err)
		}
		outVal.Event.AccountIdentifier = outVal.Account.Identifier
		outVal.EventYear.EventIdentifier = outVal.Event.Identifier
		return &outVal, nil
	}
	// a read that was cut short looks like there isn't one
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("error reading account and event from database: %v", err)
	}
	return nil, nil
}

// GetEventAndYear Gets an event and eventyear.
// Each query is read with QueryRow so its connection goes back to the pool before the next
// query asks for one. Holding the first query's rows open while waiting on a second connection
// let concurrent calls take every pooled connection and wait on each other until they timed out.
func (p *Postgres) GetEventAndYear(slug, year string) (*types.MultiGet, error) {
	db, err := p.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	var eventRow, countRow pgx.Row
	if year == "" {
		eventRow = db.QueryRow(
			ctx,
			"SELECT "+
				"account_id, y.event_id, event_name, slug, website, image, contact_email, access_restricted, event_type, "+
				"event_year_id, year, date_time, days_allowed, cert_name, ranking_type, time_zone "+
				"FROM event NATURAL JOIN event_year y INNER JOIN "+
				"(SELECT event_id AS e_id, MAX(date_time) AS d_time FROM event_year WHERE year_deleted=FALSE GROUP BY e_id) AS g ON g.e_id=y.event_id AND g.d_time=y.date_time "+
				"WHERE event_deleted=FALSE AND year_deleted=FALSE AND slug=$1",
			slug,
		)
	} else {
		eventRow = db.QueryRow(
			ctx,
			"SELECT "+
				"account_id, event_id, event_name, slug, website, image, contact_email, access_restricted, event_type, "+
				"event_year_id, year, date_time, days_allowed, cert_name, ranking_type, time_zone "+
				"FROM event NATURAL JOIN event_year WHERE event_deleted=FALSE AND year_deleted=FALSE AND slug=$1 AND year=$2",
			slug,
			year,
		)
	}
	var distCount = 0
	outVal := types.MultiGet{
		Event:         &types.Event{},
		EventYear:     &types.EventYear{},
		DistanceCount: &distCount,
	}
	err = eventRow.Scan(
		&outVal.Event.AccountIdentifier,
		&outVal.Event.Identifier,
		&outVal.Event.Name,
		&outVal.Event.Slug,
		&outVal.Event.Website,
		&outVal.Event.Image,
		&outVal.Event.ContactEmail,
		&outVal.Event.AccessRestricted,
		&outVal.Event.Type,
		&outVal.EventYear.Identifier,
		&outVal.EventYear.Year,
		&outVal.EventYear.DateTime,
		&outVal.EventYear.DaysAllowed,
		&outVal.Event.CertificateName,
		&outVal.EventYear.RankingType,
		&outVal.EventYear.TimeZone,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("error getting values for account and event: %v", err)
	}
	outVal.EventYear.EventIdentifier = outVal.Event.Identifier
	if year == "" {
		countRow = db.QueryRow(
			ctx,
			"SELECT COUNT(DISTINCT distance) AS dist_count FROM event NATURAL JOIN event_year y INNER JOIN "+
				"(SELECT event_id AS e_id, MAX(date_time) AS d_time FROM event_year WHERE year_deleted=FALSE GROUP BY e_id) AS g ON g.e_id=y.event_id AND g.d_time=y.date_time "+
				"NATURAL JOIN person "+
				" WHERE event_deleted=FALSE AND year_deleted=FALSE and slug=$1",
			slug,
		)
	} else {
		countRow = db.QueryRow(
			ctx,
			"SELECT COUNT(DISTINCT distance) AS dist_count "+
				"FROM person NATURAL JOIN event_year "+
				"NATURAL JOIN event "+
				" WHERE event_deleted=FALSE AND year_deleted=FALSE AND slug=$1 AND year=$2",
			slug,
			year,
		)
	}
	if err = countRow.Scan(&distCount); err != nil {
		return nil, fmt.Errorf("error getting distance count from database: %v", err)
	}
	return &outVal, nil
}

// GetKeyAndAccount Gets an account and key based upon the key value.
func (p *Postgres) GetKeyAndAccount(key string) (*types.MultiKey, error) {
	db, err := p.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.Query(
		ctx,
		"SELECT "+
			"account_id, account_name, account_email, account_type, COALESCE(account_auth_id, 0), "+
			"key_value, key_type, allowed_hosts, valid_until "+
			"FROM account NATURAL JOIN api_key WHERE account_deleted=FALSE AND key_deleted=FALSE AND key_value=$1",
		key,
	)
	if err != nil {
		res.Close()
		return nil, fmt.Errorf("error getting account and event from database: %v", err)
	}
	defer res.Close()
	if res.Next() {
		outVal := types.MultiKey{
			Key:     &types.Key{},
			Account: &types.Account{},
		}
		err := res.Scan(
			&outVal.Account.Identifier,
			&outVal.Account.Name,
			&outVal.Account.Email,
			&outVal.Account.Type,
			&outVal.Account.AuthIdentifier,
			&outVal.Key.Value,
			&outVal.Key.Type,
			&outVal.Key.AllowedHosts,
			&outVal.Key.ValidUntil,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting values for account and event: %v", err)
		}
		outVal.Key.AccountIdentifier = outVal.Account.Identifier
		return &outVal, nil
	}
	// a read that was cut short looks like there isn't one
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("error reading account and event from database: %v", err)
	}
	return nil, nil
}

