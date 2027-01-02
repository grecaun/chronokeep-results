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
	"time"

	"chronokeep/results/types"
)

// Version 29 adds a time zone to each event year. Years that don't have one are blank, and are otherwise the same.
func TestUpgradeAddsTimeZones(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("Error setting up tests. %v", err)
	}
	defer finalize(t)
	setupAccountTests()
	account, _ := db.AddAccount(accounts[0])
	event, err := db.AddEvent(types.Event{AccountIdentifier: account.Identifier, Name: "Event 1", Slug: "event1"})
	if err != nil {
		t.Fatalf("Error adding event: %v", err)
	}
	year, err := db.AddEventYear(types.EventYear{
		EventIdentifier: event.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 10, 06, 9, 0, 0, 0, time.UTC),
		DaysAllowed:     2,
		RankingType:     "chip",
	})
	if err != nil {
		t.Fatalf("Error adding event year: %v", err)
	}
	// Put the database back to how version 28 had it.
	if _, err = db.db.Exec(context.Background(), "ALTER TABLE event_year DROP COLUMN time_zone;"); err != nil {
		t.Fatalf("Error removing the time zone: %v", err)
	}
	db.SetSetting("version", "28")

	if err = db.updateTables(28, 29); err != nil {
		t.Fatalf("Error updating to version 29: %v", err)
	}

	if version := db.checkVersion(); version != 29 {
		t.Errorf("Version set to %d, expected 29", version)
	}
	found, err := db.GetEventYear("event1", "2021")
	if err != nil || found == nil || !found.Equals(year) {
		t.Fatalf("Expected event year %+v, found %+v: %v", *year, found, err)
	}
	found.TimeZone = "America/New_York"
	if err = db.UpdateEventYear(*found); err != nil {
		t.Fatalf("Error updating event year: %v", err)
	}
	both, err := db.GetEventAndYear("event1", "2021")
	if err != nil || both == nil || both.EventYear == nil || both.EventYear.TimeZone != "America/New_York" {
		t.Errorf("The time zone wasn't saved: %+v, %v", both, err)
	}
}
