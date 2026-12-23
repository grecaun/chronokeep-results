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
	"context"
	"testing"
)

// A read the database never answered isn't the same as there being nothing to read.
func TestReadThatFailsIsAnError(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	tx, err := db.db.Begin(context.Background())
	if err != nil {
		t.Fatalf("Error starting transaction: %v", err)
	}
	defer tx.Rollback(context.Background())
	// Run once on another connection first, so it's the read itself that fails and not getting the query ready.
	if _, err = db.GetBlockedEmails(); err != nil {
		t.Fatalf("Error getting blocked emails: %v", err)
	}
	if _, err = tx.Exec(context.Background(), "LOCK TABLE banned_emails IN ACCESS EXCLUSIVE MODE;"); err != nil {
		t.Fatalf("Error locking table: %v", err)
	}
	emails, err := db.GetBlockedEmails()
	if err == nil {
		t.Errorf("Expected an error, got %d emails", len(emails))
	}
}
