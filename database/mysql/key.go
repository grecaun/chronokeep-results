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

// GetAccountKeys Gets all keys associated with an account.
func (m *MySQL) GetAccountKeys(account int64) ([]types.Key, error) {
	db, err := m.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.QueryContext(
		ctx,
		"SELECT account_id, key_name, key_value, key_type, allowed_hosts, valid_until FROM api_key WHERE key_deleted=FALSE AND account_id=?;",
		account,
	)
	if err != nil {
		return nil, fmt.Errorf("error retrieving key: %v", err)
	}
	defer res.Close()
	var outKeys []types.Key
	for res.Next() {
		var key types.Key
		err := res.Scan(
			&key.AccountIdentifier,
			&key.Name,
			&key.Value,
			&key.Type,
			&key.AllowedHosts,
			&key.ValidUntil,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting key: %v", err)
		}
		outKeys = append(outKeys, key)
	}
	// a read that was cut short looks like it's done
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("error reading key: %v", err)
	}
	return outKeys, nil
}

// GetKey Gets a key based on its key value.
func (m *MySQL) GetKey(key string) (*types.Key, error) {
	db, err := m.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.QueryContext(
		ctx,
		"SELECT account_id, key_name, key_value, key_type, allowed_hosts, valid_until FROM api_key WHERE key_deleted=FALSE AND key_value=?;",
		key,
	)
	if err != nil {
		return nil, fmt.Errorf("error retrieving key: %v", err)
	}
	defer res.Close()
	var outKey types.Key
	if res.Next() {
		err := res.Scan(
			&outKey.AccountIdentifier,
			&outKey.Name,
			&outKey.Value,
			&outKey.Type,
			&outKey.AllowedHosts,
			&outKey.ValidUntil,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting key: %v", err)
		}
	} else {
		// a read that was cut short looks like there isn't one
		if err := res.Err(); err != nil {
			return nil, fmt.Errorf("error reading key: %v", err)
		}
		return nil, nil
	}
	return &outKey, nil
}

// AddKey Adds a key to the database.
func (m *MySQL) AddKey(key types.Key) (*types.Key, error) {
	db, err := m.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.ExecContext(
		ctx,
		"INSERT INTO api_key(account_id, key_name, key_value, key_type, allowed_hosts, valid_until) VALUES (?, ?, ?, ?, ?, ?);",
		key.AccountIdentifier,
		key.Name,
		key.Value,
		key.Type,
		key.AllowedHosts,
		key.ValidUntil,
	)
	if err != nil {
		return nil, fmt.Errorf("unable to add key: %v", err)
	}
	_, err = res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("unable to determine ID for key: %v", err)
	}
	return &types.Key{
		AccountIdentifier: key.AccountIdentifier,
		Name:              key.Name,
		Value:             key.Value,
		Type:              key.Type,
		AllowedHosts:      key.AllowedHosts,
		ValidUntil:        key.ValidUntil,
	}, nil
}

// DeleteKey Deletes a key from view. Does not permanently delete a key.
func (m *MySQL) DeleteKey(key types.Key) error {
	db, err := m.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.ExecContext(
		ctx,
		"UPDATE api_key SET key_deleted=TRUE WHERE key_deleted=FALSE AND key_value=?;",
		key.Value,
	)
	if err != nil {
		return fmt.Errorf("error deleting key: %v", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("error checking rows affected on delete key: %v", err)
	}
	if rows != 1 {
		return fmt.Errorf("error deleting key, rows affected: %v", err)
	}
	return nil
}

// UpdateKey Updates information for a key.  Cannot change account_id or value.
func (m *MySQL) UpdateKey(key types.Key) error {
	db, err := m.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.ExecContext(
		ctx,
		"UPDATE api_key SET key_name=?, key_type=?, allowed_hosts=?, valid_until=? WHERE key_deleted=FALSE AND key_value=?;",
		key.Name,
		key.Type,
		key.AllowedHosts,
		key.ValidUntil,
		key.Value,
	)
	if err != nil {
		return fmt.Errorf("error updating key: %v", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("error checking rows affected on update key: %v", err)
	}
	if rows != 1 {
		return fmt.Errorf("error updating key, rows affected: %v", err)
	}
	return nil
}

