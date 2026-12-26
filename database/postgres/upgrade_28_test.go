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

// Version 28 removes the text subscriptions, and keeps the lists of who asked not to be contacted.
func TestUpgradeRemovesTextSubscriptions(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("Error setting up tests. %v", err)
	}
	defer finalize(t)
	if _, err = db.db.Exec(context.Background(), "SELECT * FROM sms_subscriptions;"); err == nil {
		t.Fatal("A new database has text subscriptions.")
	}
	if _, err = db.AddBlockedEmail("ann@test.com"); err != nil {
		t.Fatalf("Error blocking an email: %v", err)
	}
	if err = db.AddBlockedPhone("+15555550100"); err != nil {
		t.Fatalf("Error blocking a phone: %v", err)
	}
	// Put the database back to how version 27 had it.
	_, err = db.db.Exec(context.Background(), "CREATE TABLE IF NOT EXISTS sms_subscriptions("+
		"event_year_id BIGINT NOT NULL, "+
		"bib VARCHAR(100) NOT NULL, "+
		"first VARCHAR(100) NOT NULL, "+
		"last VARCHAR(100) NOT NULL, "+
		"phone VARCHAR(15) NOT NULL, "+
		"CONSTRAINT one_subscription UNIQUE (event_year_id, bib, first, last, phone), "+
		"FOREIGN KEY (event_year_id) REFERENCES event_year(event_year_id)"+
		");")
	if err != nil {
		t.Fatalf("Error adding the text subscriptions table: %v", err)
	}
	db.SetSetting("version", "27")

	if err = db.updateTables(27, 28); err != nil {
		t.Fatalf("Error updating to version 28: %v", err)
	}

	if version := db.checkVersion(); version != 28 {
		t.Errorf("Version set to %d, expected 28", version)
	}
	if _, err = db.db.Exec(context.Background(), "SELECT * FROM sms_subscriptions;"); err == nil {
		t.Error("The text subscriptions are still there.")
	}
	emails, err := db.GetBlockedEmails()
	if err != nil || len(emails) != 1 {
		t.Errorf("Blocked emails are %v, expected 1: %v", emails, err)
	}
	phones, err := db.GetBlockedPhones()
	if err != nil || len(phones) != 1 {
		t.Errorf("Blocked phones are %v, expected 1: %v", phones, err)
	}
}
