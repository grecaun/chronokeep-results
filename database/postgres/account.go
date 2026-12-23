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

func (p *Postgres) getAccountInternal(email, key *string, id, authID *int64) (*types.Account, error) {
	db, err := p.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	var res pgx.Rows
	if email != nil {
		res, err = db.Query(
			ctx,
			"SELECT account_id, account_name, account_email, account_type, COALESCE(account_auth_id, 0) FROM account WHERE account_deleted=FALSE "+
				"AND LOWER(account_email)=LOWER($1);",
			email,
		)
	} else if key != nil {
		res, err = db.Query(
			ctx,
			"SELECT account_id, account_name, account_email, account_type, COALESCE(account_auth_id, 0) FROM account NATURAL JOIN api_key WHERE "+
				"account_deleted=FALSE AND key_deleted=FALSE AND key_value=$1;",
			key,
		)
	} else if id != nil {
		res, err = db.Query(
			ctx,
			"SELECT account_id, account_name, account_email, account_type, COALESCE(account_auth_id, 0) FROM account WHERE account_deleted=FALSE "+
				"AND account_id=$1;",
			id,
		)
	} else if authID != nil {
		res, err = db.Query(
			ctx,
			"SELECT account_id, account_name, account_email, account_type, COALESCE(account_auth_id, 0) FROM account WHERE account_deleted=FALSE "+
				"AND account_auth_id=$1;",
			authID,
		)
	} else {
		return nil, errors.New("no valid identifying value provided to internal method")
	}
	if err != nil {
		return nil, fmt.Errorf("error retrieving account: %v", err)
	}
	defer res.Close()
	var outAccount types.Account
	if res.Next() {
		err := res.Scan(
			&outAccount.Identifier,
			&outAccount.Name,
			&outAccount.Email,
			&outAccount.Type,
			&outAccount.AuthIdentifier,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting account information: %v", err)
		}
	} else {
		// a read that was cut short looks like there isn't one
		if err := res.Err(); err != nil {
			return nil, fmt.Errorf("error reading account: %v", err)
		}
		return nil, nil
	}
	return &outAccount, nil
}

// GetLinkedAccounts Gets a list of accounts linked to the account with the id provided.
func (p *Postgres) GetLinkedAccounts(account int64) ([]types.Account, error) {
	db, err := p.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.Query(
		ctx,
		"SELECT a.account_id, a.account_name, a.account_email, a.account_type, COALESCE(a.account_auth_id, 0) FROM account a JOIN linked_accounts l ON "+
			"a.account_id = l.sub_account_id JOIN account b ON l.main_account_id=b.account_id WHERE b.account_id=$1 "+
			"AND a.account_deleted=FALSE AND b.account_deleted=FALSE;",
		account,
	)
	if err != nil {
		return nil, fmt.Errorf("error retrieving account: %v", err)
	}
	defer res.Close()
	var outAccounts []types.Account
	for res.Next() {
		var account types.Account
		err := res.Scan(
			&account.Identifier,
			&account.Name,
			&account.Email,
			&account.Type,
			&account.AuthIdentifier,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting account information: %v", err)
		}
		outAccounts = append(outAccounts, account)
	}
	// a read that was cut short looks like it's done
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("error reading account: %v", err)
	}
	return outAccounts, nil
}

// GetAllLinks Gets every link between two accounts, by their emails.
func (p *Postgres) GetAllLinks() ([]types.AccountLink, error) {
	db, err := p.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.Query(
		ctx,
		"SELECT b.account_email, a.account_email FROM linked_accounts l JOIN account a ON a.account_id=l.sub_account_id "+
			"JOIN account b ON b.account_id=l.main_account_id WHERE a.account_deleted=FALSE AND b.account_deleted=FALSE;",
	)
	if err != nil {
		return nil, fmt.Errorf("error retrieving account links: %v", err)
	}
	defer res.Close()
	outLinks := []types.AccountLink{}
	for res.Next() {
		var link types.AccountLink
		err := res.Scan(
			&link.Main,
			&link.Sub,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting account link: %v", err)
		}
		outLinks = append(outLinks, link)
	}
	// a read that was cut short looks like it's done
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("error reading account links: %v", err)
	}
	return outLinks, nil
}

// LinkAccounts Links one accoutn to another.
func (p *Postgres) LinkAccounts(main types.Account, sub types.Account) error {
	if sub.Type != "registration" {
		return errors.New("cannot link a non-registration account to another account")
	}
	if main.Type == "registration" {
		return errors.New("cannot link to a registration account")
	}
	db, err := p.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	tx, err := db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("unable to start transaction: %v", err)
	}
	// does nothing once the transaction is committed; otherwise frees its connection
	defer tx.Rollback(ctx)
	_, err = tx.Exec(
		ctx,
		"INSERT INTO linked_accounts(main_account_id, sub_account_id) VALUES ($1,$2) "+
			"ON CONFLICT (main_account_id, sub_account_id) DO NOTHING;",
		main.Identifier,
		sub.Identifier,
	)
	if err != nil {
		return fmt.Errorf("unable to link accounts: %v", err)
	}
	err = tx.Commit(ctx)
	if err != nil {
		tx.Rollback(ctx)
		return fmt.Errorf("error committing transaction: %v", err)
	}
	return nil
}

// UnlinkAccounts Removed account links.
func (p *Postgres) UnlinkAccounts(main types.Account, sub types.Account) error {
	db, err := p.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	_, err = db.Exec(
		ctx,
		"DELETE FROM linked_accounts WHERE main_account_id=$1 AND sub_account_id=$2;",
		main.Identifier,
		sub.Identifier,
	)
	if err != nil {
		return fmt.Errorf("error removing account link: %v", err)
	}
	return nil
}

// GetAccount Gets an account based on the email address provided.
func (p *Postgres) GetAccount(email string) (*types.Account, error) {
	return p.getAccountInternal(&email, nil, nil, nil)
}

// GetAccountByKey Gets an account based upon an API key provided.
func (p *Postgres) GetAccountByKey(key string) (*types.Account, error) {
	return p.getAccountInternal(nil, &key, nil, nil)
}

// GetAccoutByID Gets an account based upon the Account ID.
func (p *Postgres) GetAccountByID(id int64) (*types.Account, error) {
	return p.getAccountInternal(nil, nil, &id, nil)
}

// GetAccountByAuthID Gets an account based upon its id in the accounts API.
func (p *Postgres) GetAccountByAuthID(id int64) (*types.Account, error) {
	return p.getAccountInternal(nil, nil, nil, &id)
}

// GetAccounts Get all accounts that have not been deleted.
func (p *Postgres) GetAccounts() ([]types.Account, error) {
	db, err := p.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.Query(
		ctx,
		"SELECT account_id, account_name, account_email, account_type, COALESCE(account_auth_id, 0) FROM account WHERE account_deleted=FALSE;",
	)
	if err != nil {
		return nil, fmt.Errorf("error retrieving accounts: %v", err)
	}
	defer res.Close()
	var outAccounts []types.Account
	for res.Next() {
		var account types.Account
		err := res.Scan(
			&account.Identifier,
			&account.Name,
			&account.Email,
			&account.Type,
			&account.AuthIdentifier,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting account information: %v", err)
		}
		outAccounts = append(outAccounts, account)
	}
	// a read that was cut short looks like it's done
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("error reading accounts: %v", err)
	}
	return outAccounts, nil
}

// AddAccount Adds an account to the database. Passwords are kept by the accounts API, so the
// password column is left empty.
func (p *Postgres) AddAccount(account types.Account) (*types.Account, error) {
	var authID *int64
	if account.AuthIdentifier != 0 {
		authID = &account.AuthIdentifier
	}
	db, err := p.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	var id int64
	err = db.QueryRow(
		ctx,
		"INSERT INTO account(account_name, account_email, account_type, account_password, account_auth_id) VALUES ($1, $2, $3, '', $4) RETURNING (account_id);",
		account.Name,
		account.Email,
		account.Type,
		authID,
	).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("unable to add account: %v", err)
	}
	return &types.Account{
		Identifier:     id,
		Name:           account.Name,
		Email:          account.Email,
		Type:           account.Type,
		AuthIdentifier: account.AuthIdentifier,
	}, nil
}

// DeleteAccount Deletes an account from view, does not permanently delete from database.
// This does not delete events associated with this account, but does set keys to deleted.
func (p *Postgres) DeleteAccount(id int64) error {
	db, err := p.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	tx, err := db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("unable to start transaction: %v", err)
	}
	// does nothing once the transaction is committed; otherwise frees its connection
	defer tx.Rollback(ctx)
	res, err := tx.Exec(
		ctx,
		"UPDATE account SET account_deleted=TRUE WHERE account_id=$1",
		id,
	)
	if err != nil {
		tx.Rollback(ctx)
		return fmt.Errorf("error deleting account: %v", err)
	}
	if res.RowsAffected() != 1 {
		tx.Rollback(ctx)
		return fmt.Errorf("error deleting account, rows affected: %v", res.RowsAffected())
	}
	_, err = tx.Exec(
		ctx,
		"UPDATE api_key SET key_deleted=TRUE WHERE account_id=$1",
		id,
	)
	if err != nil {
		tx.Rollback(ctx)
		return fmt.Errorf("error deleting keys attached to account: %v", err)
	}
	err = tx.Commit(ctx)
	if err != nil {
		tx.Rollback(ctx)
		return fmt.Errorf("error committing transaction: %v", err)
	}
	return nil
}

// ResurrectAccount Brings an account out of the deleted state.
func (p *Postgres) ResurrectAccount(email string) error {
	db, err := p.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.Exec(
		ctx,
		"UPDATE account SET account_deleted=FALSE WHERE LOWER(account_email)=LOWER($1)",
		email,
	)
	if err != nil {
		return fmt.Errorf("error resurrecting account: %v", err)
	}
	if res.RowsAffected() != 1 {
		return fmt.Errorf("error resurrecting account, rows affected: %v", res.RowsAffected())
	}
	return nil
}

// ReleaseEmail gives every account but keep, deleted or not, that has the email (in any case)
// released-<id>@accounts.invalid instead, which nobody can have since .invalid never exists.
func (p *Postgres) ReleaseEmail(email string, keep int64) error {
	db, err := p.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	_, err = db.Exec(
		ctx,
		"UPDATE account SET account_email='released-' || account_id || '@accounts.invalid' WHERE LOWER(account_email)=LOWER($1) AND account_id<>$2;",
		email,
		keep,
	)
	if err != nil {
		return fmt.Errorf("error releasing account email: %v", err)
	}
	return nil
}

// GetDeletedAccount Returns a deleted account.
func (p *Postgres) GetDeletedAccount(email string) (*types.Account, error) {
	db, err := p.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.Query(
		ctx,
		"SELECT account_id, account_name, account_email, account_type, COALESCE(account_auth_id, 0) FROM account WHERE account_deleted=TRUE AND LOWER(account_email)=LOWER($1);",
		email,
	)
	if err != nil {
		return nil, fmt.Errorf("error retrieving account: %v", err)
	}
	defer res.Close()
	var outAccount types.Account
	if res.Next() {
		err := res.Scan(
			&outAccount.Identifier,
			&outAccount.Name,
			&outAccount.Email,
			&outAccount.Type,
			&outAccount.AuthIdentifier,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting account information: %v", err)
		}
	} else {
		// a read that was cut short looks like there isn't one
		if err := res.Err(); err != nil {
			return nil, fmt.Errorf("error reading account: %v", err)
		}
		return nil, nil
	}
	return &outAccount, nil
}

// UpdateAccount Updates an account's name, email, type and accounts API id, found by its id.
func (p *Postgres) UpdateAccount(account types.Account) error {
	var authID *int64
	if account.AuthIdentifier != 0 {
		authID = &account.AuthIdentifier
	}
	db, err := p.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.Exec(
		ctx,
		"UPDATE account SET account_name=$1, account_email=$2, account_type=$3, account_auth_id=$4 WHERE account_deleted=FALSE AND account_id=$5",
		account.Name,
		account.Email,
		account.Type,
		authID,
		account.Identifier,
	)
	if err != nil {
		return fmt.Errorf("error updating account: %v", err)
	}
	if res.RowsAffected() != 1 {
		return fmt.Errorf("error updating account, rows affected: %v", res.RowsAffected())
	}
	// Registration accounts can't have keys, so an account that's become one loses any it had.
	if account.Type == "registration" {
		_, err = db.Exec(
			ctx,
			"UPDATE api_key SET key_deleted=TRUE WHERE key_deleted=FALSE AND account_id=$1;",
			account.Identifier,
		)
		if err != nil {
			return fmt.Errorf("error deleting registration account keys: %v", err)
		}
	}
	return nil
}
