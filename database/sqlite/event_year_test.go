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
	"testing"
	"time"
)

func setupEventYearTests() {
	if len(accounts) < 1 {
		accounts = []types.Account{
			{
				Name:     "John Smith",
				Email:    "j@test.com",
				Type:     "admin",
			},
			{
				Name:     "Rose MacDonald",
				Email:    "rose2004@test.com",
				Type:     "paid",
			},
		}
	}
}

func TestAddEventYear(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("Error setting up test. %v", err)
	}
	defer finalize(t)
	setupEventYearTests()
	account1, _ := db.AddAccount(accounts[0])
	account2, _ := db.AddAccount(accounts[1])
	event1 := &types.Event{
		AccountIdentifier: account1.Identifier,
		Name:              "Event 1",
		Slug:              "event1",
		ContactEmail:      "event1@test.com",
		AccessRestricted:  false,
	}
	event2 := &types.Event{
		AccountIdentifier: account2.Identifier,
		Name:              "Event 2",
		Slug:              "event2",
		ContactEmail:      "event2@test.com",
		AccessRestricted:  true,
	}
	event1, _ = db.AddEvent(*event1)
	event2, _ = db.AddEvent(*event2)
	eventYear1 := &types.EventYear{
		EventIdentifier: event1.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 10, 06, 9, 1, 15, 0, time.Local),
		DaysAllowed:     1,
		RankingType:     "chip",
	}
	eventYear2 := &types.EventYear{
		EventIdentifier: event1.Identifier,
		Year:            "2020",
		DateTime:        time.Date(2020, 10, 05, 9, 0, 0, 0, time.Local),
		DaysAllowed:     2,
		RankingType:     "gun",
	}
	eventYear3 := &types.EventYear{
		EventIdentifier: event2.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 04, 05, 11, 0, 0, 0, time.Local),
		DaysAllowed:     3,
		RankingType:     "chip",
	}
	eventYear4 := &types.EventYear{
		EventIdentifier: event2.Identifier,
		Year:            "2020",
		DateTime:        time.Date(2021, 04, 05, 11, 0, 0, 0, time.Local),
		DaysAllowed:     4,
		RankingType:     "gun",
	}
	out, err := db.AddEventYear(*eventYear1)
	if err != nil {
		t.Fatalf("Error adding event year: %v", err)
	}
	if !out.Equals(eventYear1) {
		t.Errorf("Expected event year %+v, found %+v.", *eventYear1, *out)
	}
	out, err = db.AddEventYear(*eventYear2)
	if err != nil {
		t.Fatalf("Error adding event year: %v", err)
	}
	if !out.Equals(eventYear2) {
		t.Errorf("Expected event year %+v, found %+v.", *eventYear2, *out)
	}
	out, err = db.AddEventYear(*eventYear3)
	if err != nil {
		t.Fatalf("Error adding event year: %v", err)
	}
	if !out.Equals(eventYear3) {
		t.Errorf("Expected event year %+v, found %+v.", *eventYear3, *out)
	}
	out, err = db.AddEventYear(*eventYear4)
	if err != nil {
		t.Fatalf("Error adding event year: %v", err)
	}
	if !out.Equals(eventYear4) {
		t.Errorf("Expected event year %+v, found %+v.", *eventYear4, *out)
	}
}

func TestGetEventYear(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("Error setting up test. %v", err)
	}
	defer finalize(t)
	setupEventYearTests()
	account1, _ := db.AddAccount(accounts[0])
	account2, _ := db.AddAccount(accounts[1])
	event1 := &types.Event{
		AccountIdentifier: account1.Identifier,
		Name:              "Event 1",
		Slug:              "event1",
		ContactEmail:      "event1@test.com",
		AccessRestricted:  false,
	}
	event2 := &types.Event{
		AccountIdentifier: account2.Identifier,
		Name:              "Event 2",
		Slug:              "event2",
		ContactEmail:      "event2@test.com",
		AccessRestricted:  true,
	}
	event1, _ = db.AddEvent(*event1)
	event2, _ = db.AddEvent(*event2)
	eventYear1 := &types.EventYear{
		EventIdentifier: event1.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 10, 06, 9, 1, 15, 0, time.Local),
		DaysAllowed:     1,
		RankingType:     "chip",
	}
	eventYear2 := &types.EventYear{
		EventIdentifier: event1.Identifier,
		Year:            "2020",
		DateTime:        time.Date(2020, 10, 05, 9, 0, 0, 0, time.Local),
		DaysAllowed:     2,
		RankingType:     "gun",
	}
	eventYear3 := &types.EventYear{
		EventIdentifier: event2.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 04, 05, 11, 0, 0, 0, time.Local),
		DaysAllowed:     3,
		RankingType:     "chip",
	}
	eventYear4 := &types.EventYear{
		EventIdentifier: event2.Identifier,
		Year:            "2020",
		DateTime:        time.Date(2021, 04, 05, 11, 0, 0, 0, time.Local),
		DaysAllowed:     4,
		RankingType:     "gun",
	}
	db.AddEventYear(*eventYear1)
	db.AddEventYear(*eventYear2)
	db.AddEventYear(*eventYear3)
	db.AddEventYear(*eventYear4)
	eyear, err := db.GetEventYear(event1.Slug, eventYear1.Year)
	if err != nil {
		t.Fatalf("Error getting event year: %v", err)
	}
	if !eyear.Equals(eventYear1) {
		t.Errorf("Expected event year %+v, found %+v.", *eventYear1, *eyear)
	}
	eyear, err = db.GetEventYear(event1.Slug, eventYear2.Year)
	if err != nil {
		t.Fatalf("Error getting event year: %v", err)
	}
	if !eyear.Equals(eventYear2) {
		t.Errorf("Expected event year %+v, found %+v.", *eventYear2, *eyear)
	}
	eyear, err = db.GetEventYear(event2.Slug, eventYear3.Year)
	if err != nil {
		t.Fatalf("Error getting event year: %v", err)
	}
	if !eyear.Equals(eventYear3) {
		t.Errorf("Expected event year %+v, found %+v.", *eventYear3, *eyear)
	}
	eyear, err = db.GetEventYear(event2.Slug, eventYear4.Year)
	if err != nil {
		t.Fatalf("Error getting event year: %v", err)
	}
	if !eyear.Equals(eventYear4) {
		t.Errorf("Expected event year %+v, found %+v.", *eventYear4, *eyear)
	}
	eyear, err = db.GetEventYear(event1.Slug, "2000")
	if err != nil {
		t.Fatalf("Error getting event year: %v", err)
	}
	if eyear != nil {
		t.Errorf("Expected a nil event year but found %+v.", *eyear)
	}
	eyear, err = db.GetEventYear("testevent", "2000")
	if err != nil {
		t.Fatalf("Error getting event year: %v", err)
	}
	if eyear != nil {
		t.Errorf("Expected a nil event year but found %+v.", *eyear)
	}
}

func TestGetEventYears(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("Error setting up test. %v", err)
	}
	defer finalize(t)
	setupEventYearTests()
	account1, _ := db.AddAccount(accounts[0])
	account2, _ := db.AddAccount(accounts[1])
	event1 := &types.Event{
		AccountIdentifier: account1.Identifier,
		Name:              "Event 1",
		Slug:              "event1",
		ContactEmail:      "event1@test.com",
		AccessRestricted:  false,
	}
	event2 := &types.Event{
		AccountIdentifier: account2.Identifier,
		Name:              "Event 2",
		Slug:              "event2",
		ContactEmail:      "event2@test.com",
		AccessRestricted:  true,
	}
	event3 := &types.Event{
		AccountIdentifier: account2.Identifier,
		Name:              "Event 3",
		Slug:              "event3",
		ContactEmail:      "event3@test.com",
		AccessRestricted:  true,
	}
	event1, _ = db.AddEvent(*event1)
	event2, _ = db.AddEvent(*event2)
	event3, _ = db.AddEvent(*event3)
	eventYear1 := &types.EventYear{
		EventIdentifier: event1.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 10, 06, 9, 1, 15, 0, time.Local),
		DaysAllowed:     1,
		RankingType:     "chip",
	}
	eventYear2 := &types.EventYear{
		EventIdentifier: event1.Identifier,
		Year:            "2020",
		DateTime:        time.Date(2020, 10, 05, 9, 0, 0, 0, time.Local),
		DaysAllowed:     2,
		RankingType:     "gun",
	}
	eventYear3 := &types.EventYear{
		EventIdentifier: event2.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 04, 05, 11, 0, 0, 0, time.Local),
		DaysAllowed:     3,
		RankingType:     "chip",
	}
	eventYear4 := &types.EventYear{
		EventIdentifier: event2.Identifier,
		Year:            "2020",
		DateTime:        time.Date(2021, 04, 05, 11, 0, 0, 0, time.Local),
		DaysAllowed:     4,
		RankingType:     "gun",
	}
	db.AddEventYear(*eventYear1)
	db.AddEventYear(*eventYear2)
	db.AddEventYear(*eventYear3)
	db.AddEventYear(*eventYear4)
	years, err := db.GetEventYears(event1.Slug)
	if err != nil {
		t.Fatalf("Error getting event years: %v", err)
	}
	if len(years) != 2 {
		t.Errorf("Expected %v years but found %v.", 2, len(years))
	}
	if (!years[0].Equals(eventYear1) && !years[0].Equals(eventYear2)) ||
		(!years[1].Equals(eventYear1) && !years[1].Equals(eventYear2)) {
		t.Errorf("Event years expected %+v %+v; Found %+v %+v;", *eventYear1, *eventYear2, years[0], years[1])
	}
	years, err = db.GetEventYears(event2.Slug)
	if err != nil {
		t.Fatalf("Error getting event years: %v", err)
	}
	if len(years) != 2 {
		t.Errorf("Expected %v years but found %v.", 2, len(years))
	}
	if (!years[0].Equals(eventYear3) && !years[0].Equals(eventYear4)) ||
		(!years[1].Equals(eventYear3) && !years[1].Equals(eventYear4)) {
		t.Errorf("Event years expected %+v %+v; Found %+v %+v;", *eventYear3, *eventYear4, years[0], years[1])
	}
	years, err = db.GetEventYears(event3.Slug)
	if err != nil {
		t.Fatalf("Error getting event years: %v", err)
	}
	if len(years) != 0 {
		t.Errorf("Expected %v years but found %v.", 0, len(years))
	}
}

func TestGetAllEventYears(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("Error setting up test. %v", err)
	}
	defer finalize(t)
	setupEventYearTests()
	account1, _ := db.AddAccount(accounts[0])
	account2, _ := db.AddAccount(accounts[1])
	event1 := &types.Event{
		AccountIdentifier: account1.Identifier,
		Name:              "Event 1",
		Slug:              "event1",
		ContactEmail:      "event1@test.com",
		AccessRestricted:  false,
	}
	event2 := &types.Event{
		AccountIdentifier: account2.Identifier,
		Name:              "Event 2",
		Slug:              "event2",
		ContactEmail:      "event2@test.com",
		AccessRestricted:  true,
	}
	event1, _ = db.AddEvent(*event1)
	event2, _ = db.AddEvent(*event2)
	eventYear1 := &types.EventYear{
		EventIdentifier: event1.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 10, 06, 9, 1, 15, 0, time.Local),
		DaysAllowed:     1,
		RankingType:     "chip",
	}
	eventYear2 := &types.EventYear{
		EventIdentifier: event1.Identifier,
		Year:            "2020",
		DateTime:        time.Date(2020, 10, 05, 9, 0, 0, 0, time.Local),
		DaysAllowed:     2,
		RankingType:     "gun",
	}
	eventYear3 := &types.EventYear{
		EventIdentifier: event2.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 04, 05, 11, 0, 0, 0, time.Local),
		DaysAllowed:     3,
		RankingType:     "chip",
	}
	eventYear4 := &types.EventYear{
		EventIdentifier: event2.Identifier,
		Year:            "2020",
		DateTime:        time.Date(2021, 04, 05, 11, 0, 0, 0, time.Local),
		DaysAllowed:     4,
		RankingType:     "gun",
	}
	db.AddEventYear(*eventYear1)
	db.AddEventYear(*eventYear2)
	years, err := db.GetAllEventYears()
	if err != nil {
		t.Fatalf("Error getting event years: %v", err)
	}
	if len(years) != 2 {
		t.Errorf("Expected %v years but found %v.", 2, len(years))
	}
	if (!years[0].Equals(eventYear1) && !years[0].Equals(eventYear2)) ||
		(!years[1].Equals(eventYear1) && !years[1].Equals(eventYear2)) {
		t.Errorf("Event years expected %+v %+v; Found %+v %+v;", *eventYear1, *eventYear2, years[0], years[1])
	}
	db.AddEventYear(*eventYear3)
	db.AddEventYear(*eventYear4)
	years, err = db.GetAllEventYears()
	if err != nil {
		t.Fatalf("Error getting event years: %v", err)
	}
	if len(years) != 4 {
		t.Errorf("Expected %v years but found %v.", 4, len(years))
	}
	if (!years[0].Equals(eventYear1) && !years[0].Equals(eventYear2) && !years[0].Equals(eventYear3) && !years[0].Equals(eventYear4)) ||
		(!years[1].Equals(eventYear1) && !years[1].Equals(eventYear2) && !years[1].Equals(eventYear3) && !years[1].Equals(eventYear4)) ||
		(!years[2].Equals(eventYear1) && !years[2].Equals(eventYear2) && !years[2].Equals(eventYear3) && !years[2].Equals(eventYear4)) ||
		(!years[3].Equals(eventYear1) && !years[3].Equals(eventYear2) && !years[3].Equals(eventYear3) && !years[3].Equals(eventYear4)) {
		t.Errorf("Event years expected %+v %+v; Found %+v %+v;", *eventYear3, *eventYear4, years[0], years[1])
	}
}

func TestDeleteEventYear(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("Error setting up test. %v", err)
	}
	defer finalize(t)
	setupEventYearTests()
	account1, _ := db.AddAccount(accounts[0])
	account2, _ := db.AddAccount(accounts[1])
	event1 := &types.Event{
		AccountIdentifier: account1.Identifier,
		Name:              "Event 1",
		Slug:              "event1",
		ContactEmail:      "event1@test.com",
		AccessRestricted:  false,
	}
	event2 := &types.Event{
		AccountIdentifier: account2.Identifier,
		Name:              "Event 2",
		Slug:              "event2",
		ContactEmail:      "event2@test.com",
		AccessRestricted:  true,
	}
	event1, _ = db.AddEvent(*event1)
	event2, _ = db.AddEvent(*event2)
	eventYear1 := &types.EventYear{
		EventIdentifier: event1.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 10, 06, 9, 1, 15, 0, time.Local),
		DaysAllowed:     1,
		RankingType:     "chip",
	}
	eventYear2 := &types.EventYear{
		EventIdentifier: event1.Identifier,
		Year:            "2020",
		DateTime:        time.Date(2020, 10, 05, 9, 0, 0, 0, time.Local),
		DaysAllowed:     2,
		RankingType:     "gun",
	}
	eventYear3 := &types.EventYear{
		EventIdentifier: event2.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 04, 05, 11, 0, 0, 0, time.Local),
		DaysAllowed:     3,
		RankingType:     "chip",
	}
	eventYear4 := &types.EventYear{
		EventIdentifier: event2.Identifier,
		Year:            "2020",
		DateTime:        time.Date(2021, 04, 05, 11, 0, 0, 0, time.Local),
		DaysAllowed:     4,
		RankingType:     "gun",
	}
	db.AddEventYear(*eventYear1)
	eventYear2, _ = db.AddEventYear(*eventYear2)
	eventYear3, _ = db.AddEventYear(*eventYear3)
	db.AddEventYear(*eventYear4)
	err = db.DeleteEventYear(*eventYear2)
	if err != nil {
		t.Fatalf("Error deleting event year: %v", err)
	}
	year, _ := db.GetEventYear(event1.Slug, eventYear2.Year)
	if year != nil {
		t.Errorf("Unexpectedly found deleted event year %+v.", year)
	}
	err = db.DeleteEventYear(*eventYear3)
	if err != nil {
		t.Fatalf("Error deleting event year: %v", err)
	}
	year, _ = db.GetEventYear(event2.Slug, eventYear3.Year)
	if year != nil {
		t.Errorf("Unexpectedly found deleted event year %+v.", *year)
	}
	years, _ := db.GetEventYears(event1.Slug)
	if len(years) != 1 {
		t.Errorf("Expected to find %v event years, found %v.", 1, len(years))
	}
}

func TestUpdateEventYear(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("Error setting up test. %v", err)
	}
	defer finalize(t)
	setupEventYearTests()
	account1, _ := db.AddAccount(accounts[0])
	account2, _ := db.AddAccount(accounts[1])
	event1 := &types.Event{
		AccountIdentifier: account1.Identifier,
		Name:              "Event 1",
		Slug:              "event1",
		ContactEmail:      "event1@test.com",
		AccessRestricted:  false,
	}
	event2 := &types.Event{
		AccountIdentifier: account2.Identifier,
		Name:              "Event 2",
		Slug:              "event2",
		ContactEmail:      "event2@test.com",
		AccessRestricted:  true,
	}
	event1, _ = db.AddEvent(*event1)
	event2, _ = db.AddEvent(*event2)
	eventYear1 := &types.EventYear{
		EventIdentifier: event1.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 10, 06, 9, 1, 15, 0, time.Local),
		DaysAllowed:     1,
		RankingType:     "chip",
	}
	eventYear2 := &types.EventYear{
		EventIdentifier: event1.Identifier,
		Year:            "2020",
		DateTime:        time.Date(2020, 10, 05, 9, 0, 0, 0, time.Local),
		DaysAllowed:     2,
		RankingType:     "gun",
	}
	eventYear1, _ = db.AddEventYear(*eventYear1)
	eventYear2, _ = db.AddEventYear(*eventYear2)
	eventYear1.DateTime = time.Date(2000, 10, 05, 10, 10, 0, 0, time.Local)
	eventYear1.DaysAllowed = 4
	eventYear1.RankingType = "gun"
	err = db.UpdateEventYear(*eventYear1)
	if err != nil {
		t.Fatalf("Error updating event year: %v", err)
	}
	event, _ := db.GetEventYear(event1.Slug, eventYear1.Year)
	if !event.Equals(eventYear1) {
		t.Errorf("Expected event year %+v, found %+v.", *eventYear1, *event)
	}
	eventYear2.EventIdentifier = event2.Identifier
	eventYear2.Identifier = eventYear2.Identifier + 200
	eventYear2.Year = "1999"
	eventYear2.RankingType = "chip"
	err = db.UpdateEventYear(*eventYear2)
	if err != nil {
		t.Fatalf("Error updating event year: %v", err)
	}
	event, _ = db.GetEventYear(event1.Slug, "2020")
	if event.EventIdentifier == eventYear2.EventIdentifier {
		t.Errorf("Event identifier changed, found %v", event.EventIdentifier)
	}
	if event.Identifier == eventYear2.Identifier {
		t.Errorf("Event Year Identifier changed, found %v", event.Identifier)
	}
	if event.Year == eventYear2.Year {
		t.Errorf("Event Year year value changed, found %v", event.Year)
	}
}

func TestBadDatabaseEventYear(t *testing.T) {
	db := badTestSetup(t)
	_, err := db.GetEventYear("", "")
	if err == nil {
		t.Fatal("Expected error getting event year.")
	}
	_, err = db.GetEventYears("")
	if err == nil {
		t.Fatal("Expected error getting event years.")
	}
	_, err = db.AddEventYear(types.EventYear{})
	if err == nil {
		t.Fatal("Expected error adding event year.")
	}
	err = db.DeleteEventYear(types.EventYear{})
	if err == nil {
		t.Fatal("Expected error deleting event year.")
	}
	err = db.UpdateEventYear(types.EventYear{})
	if err == nil {
		t.Fatal("Expected error updating event year.")
	}
}

func TestNoDatabaseEventYear(t *testing.T) {
	db := SQLite{}
	_, err := db.GetEventYear("", "")
	if err == nil {
		t.Fatal("Expected error getting event year.")
	}
	_, err = db.GetEventYears("")
	if err == nil {
		t.Fatal("Expected error getting event years.")
	}
	_, err = db.AddEventYear(types.EventYear{})
	if err == nil {
		t.Fatal("Expected error adding event year.")
	}
	err = db.DeleteEventYear(types.EventYear{})
	if err == nil {
		t.Fatal("Expected error deleting event year.")
	}
	err = db.UpdateEventYear(types.EventYear{})
	if err == nil {
		t.Fatal("Expected error updating event year.")
	}
}

func TestUnreadableEventYear(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("Error setting up test. %v", err)
	}
	defer finalize(t)
	setupEventYearTests()
	account, _ := db.AddAccount(accounts[0])
	event, _ := db.AddEvent(types.Event{
		AccountIdentifier: account.Identifier,
		Name:              "Event 1",
		Slug:              "event1",
	})
	_, err = db.AddEventYear(types.EventYear{
		EventIdentifier: event.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 10, 06, 9, 1, 15, 0, time.Local),
		DaysAllowed:     1,
		RankingType:     "chip",
	})
	if err != nil {
		t.Fatalf("Error adding event year. %v", err)
	}
	raw, err := db.GetDB()
	if err != nil {
		t.Fatalf("Error getting database. %v", err)
	}
	if _, err = raw.Exec("UPDATE event_year SET days_allowed='unknown';"); err != nil {
		t.Fatalf("Error changing event year. %v", err)
	}
	// a year that can't be read isn't the same as there not being any
	if years, err := db.GetEventYears("event1"); err == nil {
		t.Errorf("Expected an error getting an event's years, got %v.", years)
	}
	if years, err := db.GetAllEventYears(); err == nil {
		t.Errorf("Expected an error getting every year, got %v.", years)
	}
}
