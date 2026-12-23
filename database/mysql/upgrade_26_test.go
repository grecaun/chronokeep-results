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
	"testing"
	"time"
)

// Version 26 gives every result the type of its event, since no event scored its distances different ways before.
func TestUpgradeGivesResultsTheirEventsType(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	account, err := db.AddAccount(types.Account{Name: "John Smith", Email: "upgrade26@test.com", Type: "admin"})
	if err != nil {
		t.Fatalf("Error adding account: %v", err)
	}
	// "unknown" is what old desktop apps sent when they didn't know the event's type.
	eventTypes := map[string]string{
		"road":     "distance",
		"timed":    "time",
		"backyard": "backyardultra",
		"mystery":  "unknown",
	}
	years := make(map[string]int64)
	for slug, eventType := range eventTypes {
		event, err := db.AddEvent(types.Event{AccountIdentifier: account.Identifier, Name: slug, Slug: slug, Type: eventType})
		if err != nil {
			t.Fatalf("Error adding event %s: %v", slug, err)
		}
		year, err := db.AddEventYear(types.EventYear{
			EventIdentifier: event.Identifier,
			Year:            "2025",
			DateTime:        time.Date(2025, 6, 15, 8, 0, 0, 0, time.Local),
			DaysAllowed:     1,
			RankingType:     "gun",
		})
		if err != nil {
			t.Fatalf("Error adding event year %s: %v", slug, err)
		}
		years[slug] = year.Identifier
		_, err = db.AddResults(year.Identifier, []types.Result{
			{PersonId: "1", Bib: "1", First: "Ann", Last: "Runner", Distance: "5K", Seconds: 1500, Location: "Finish", Occurence: 1, Ranking: 1, Finish: true},
		})
		if err != nil {
			t.Fatalf("Error adding results %s: %v", slug, err)
		}
	}
	// Put the database back to how version 25 had it.
	_, err = db.db.Exec("ALTER TABLE result DROP COLUMN distance_type;")
	if err != nil {
		t.Fatalf("Error removing the result type column: %v", err)
	}
	db.SetSetting("version", "25")

	err = db.updateTables(25, 26)
	if err != nil {
		t.Fatalf("Error updating to version 26: %v", err)
	}

	want := map[string]string{"road": "distance", "timed": "time", "backyard": "backyardultra", "mystery": "distance"}
	for slug, distanceType := range want {
		results, err := db.GetResults(years[slug], 0, 0)
		if err != nil || len(results) != 1 {
			t.Fatalf("Error getting results for %s: %v (%d found)", slug, err, len(results))
		}
		if results[0].DistanceType != distanceType {
			t.Errorf("%s results are %q, expected %q", slug, results[0].DistanceType, distanceType)
		}
	}
	if version := db.checkVersion(); version != 26 {
		t.Errorf("Version set to %d, expected 26", version)
	}
}

// MySQL keeps a new column even when the rest of the update is undone, so an update that was cut off has to be able
// to carry on the next time the API starts.
func TestUpgradeCarriesOnAfterBeingCutOff(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	account, err := db.AddAccount(types.Account{Name: "John Smith", Email: "cutoff@test.com", Type: "admin"})
	if err != nil {
		t.Fatalf("Error adding account: %v", err)
	}
	event, err := db.AddEvent(types.Event{AccountIdentifier: account.Identifier, Name: "timed", Slug: "timed", Type: "time"})
	if err != nil {
		t.Fatalf("Error adding event: %v", err)
	}
	year, err := db.AddEventYear(types.EventYear{
		EventIdentifier: event.Identifier,
		Year:            "2025",
		DateTime:        time.Date(2025, 6, 15, 8, 0, 0, 0, time.Local),
		DaysAllowed:     1,
		RankingType:     "gun",
	})
	if err != nil {
		t.Fatalf("Error adding event year: %v", err)
	}
	// The columns are there, but nothing has its type and it's still version 25.
	_, err = db.AddResults(year.Identifier, []types.Result{
		{PersonId: "1", Bib: "1", First: "Ann", Last: "Runner", Distance: "5K", Seconds: 1500, Location: "Finish", Occurence: 1, Ranking: 1, Finish: true},
	})
	if err != nil {
		t.Fatalf("Error adding results: %v", err)
	}
	db.SetSetting("version", "25")

	err = db.updateTables(25, 27)
	if err != nil {
		t.Fatalf("Error updating again: %v", err)
	}
	results, err := db.GetResults(year.Identifier, 0, 0)
	if err != nil || len(results) != 1 {
		t.Fatalf("Error getting results: %v (%d found)", err, len(results))
	}
	if results[0].DistanceType != "time" {
		t.Errorf("Result is %q, expected time", results[0].DistanceType)
	}
	if version := db.checkVersion(); version != 27 {
		t.Errorf("Version set to %d, expected 27", version)
	}
}
