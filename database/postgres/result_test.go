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
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

var (
	results []types.Result
)

func setupResultTests() {
	setupAccountTests()
	results = []types.Result{
		{
			PersonId:        "100",
			Bib:             "100",
			First:           "John",
			Last:            "Smith",
			Age:             24,
			Gender:          "M",
			AgeGroup:        "20-29",
			Distance:        "1 Mile",
			Seconds:         377,
			Milliseconds:    0,
			Segment:         "",
			Location:        "Start/Finish",
			Occurence:       1,
			Ranking:         1,
			AgeRanking:      1,
			GenderRanking:   1,
			Finish:          false,
			Anonymous:       true,
			LocalTime:       "2024/05/04 11:12:12-7:00",
			Division:        "",
			DivisionRanking: -1,
		},
		{
			PersonId:        "106",
			Bib:             "106",
			First:           "Rose",
			Last:            "Johnson",
			Age:             55,
			Gender:          "F",
			AgeGroup:        "50-59",
			Distance:        "1 Mile",
			Seconds:         577,
			Milliseconds:    100,
			Segment:         "",
			Location:        "Start/Finish",
			Occurence:       1,
			Ranking:         3,
			AgeRanking:      1,
			GenderRanking:   1,
			Finish:          true,
			Anonymous:       false,
			LocalTime:       "2024/12/04 11:12:12-7:00",
			Division:        "Fab",
			DivisionRanking: 1,
		},
		{
			PersonId:        "209",
			Bib:             "209",
			First:           "Tony",
			Last:            "Starke",
			Age:             45,
			Gender:          "M",
			AgeGroup:        "40-49",
			Distance:        "1 Mile",
			Seconds:         405,
			Milliseconds:    20,
			Segment:         "",
			Location:        "Start/Finish",
			Occurence:       1,
			Ranking:         2,
			AgeRanking:      1,
			GenderRanking:   2,
			Finish:          true,
			LocalTime:       "2023/05/04 11:10:12-8:00",
			Division:        "Glorious",
			DivisionRanking: 1,
		},
		{
			PersonId:        "287",
			Bib:             "287",
			First:           "Jamie",
			Last:            "Fischer",
			Age:             35,
			Gender:          "F",
			AgeGroup:        "30-39",
			Distance:        "5 Mile",
			Seconds:         653,
			Milliseconds:    0,
			Segment:         "",
			Location:        "Start/Finish",
			Occurence:       1,
			Ranking:         4,
			AgeRanking:      1,
			GenderRanking:   2,
			Finish:          false,
			LocalTime:       "2024/02/04 11:12:15",
			Division:        "Fab",
			DivisionRanking: -1,
		},
		{
			PersonId:        "287",
			Bib:             "287",
			First:           "Jamie",
			Last:            "Fischer",
			Age:             35,
			Gender:          "F",
			AgeGroup:        "30-39",
			Distance:        "5 Mile",
			Seconds:         1003,
			Milliseconds:    0,
			Segment:         "",
			Location:        "Start/Finish",
			Occurence:       2,
			Ranking:         4,
			AgeRanking:      1,
			GenderRanking:   2,
			Finish:          true,
			LocalTime:       "2024/05/02 10:12:12-7:00",
			Division:        "Fab",
			DivisionRanking: 2,
		},
	}
}

func setupPageResultTests() {
	setupResultTests()
	results = make([]types.Result, 0)
	tmpStr := ""
	for i := 0; i < 200; i++ {
		tmpStr = strconv.Itoa(i)
		results = append(results, types.Result{
			PersonId:        tmpStr,
			Bib:             tmpStr,
			First:           "John" + tmpStr,
			Last:            "Smith",
			Age:             24,
			Gender:          "M",
			AgeGroup:        "20-29",
			Distance:        "1 Mile",
			Seconds:         377 + i*5,
			Milliseconds:    0,
			Segment:         "",
			Location:        "Start/Finish",
			Occurence:       1,
			Ranking:         i + 1,
			AgeRanking:      i + 1,
			GenderRanking:   i + 1,
			Finish:          true,
			LocalTime:       "2024/05/04 11:12:12-7:00",
			Division:        "Fab",
			DivisionRanking: i + 1,
		})
	}
	for i := 200; i < 300; i++ {
		tmpStr = strconv.Itoa(i)
		results = append(results, types.Result{
			PersonId:        tmpStr,
			Bib:             tmpStr,
			First:           "John" + tmpStr,
			Last:            "Smith",
			Age:             24,
			Gender:          "M",
			AgeGroup:        "20-29",
			Distance:        "1 Mile",
			Seconds:         377 + i*5,
			Milliseconds:    0,
			Segment:         "",
			Location:        "Start/Finish",
			Occurence:       1,
			Ranking:         i + 1,
			AgeRanking:      i + 1,
			GenderRanking:   i + 1,
			Finish:          false,
			LocalTime:       "2024/05/04 11:12:12-7:00",
			Division:        "Fab",
			DivisionRanking: i + 1,
		})
	}
	for i := 300; i < 400; i++ {
		tmpStr = strconv.Itoa(i)
		results = append(results, types.Result{
			PersonId:        tmpStr,
			Bib:             tmpStr,
			First:           "John" + tmpStr,
			Last:            "Smith",
			Age:             24,
			Gender:          "M",
			AgeGroup:        "20-29",
			Distance:        "2 Mile",
			Seconds:         377 + i*5,
			Milliseconds:    0,
			Segment:         "",
			Location:        "Start/Finish",
			Occurence:       1,
			Ranking:         i + 1,
			AgeRanking:      i + 1,
			GenderRanking:   i + 1,
			Finish:          true,
			LocalTime:       "2024/05/04 11:12:12-7:00",
			Division:        "Fab",
			DivisionRanking: i + 1,
		})
	}
	for i := 0; i < 200; i++ {
		tmpStr = strconv.Itoa(i)
		results = append(results, types.Result{
			PersonId:        tmpStr,
			Bib:             tmpStr,
			First:           "John" + tmpStr,
			Last:            "Smith",
			Age:             24,
			Gender:          "M",
			AgeGroup:        "20-29",
			Distance:        "1 Mile",
			Seconds:         0 + i,
			Milliseconds:    0,
			Segment:         "",
			Location:        "Start/Finish",
			Occurence:       0,
			Ranking:         i + 1,
			AgeRanking:      i + 1,
			GenderRanking:   i + 1,
			Finish:          false,
			LocalTime:       "2024/05/04 11:12:12-7:00",
			Division:        "Fab",
			DivisionRanking: i + 1,
		})
	}
}

func TestAddResults(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupResultTests()
	account, _ := db.AddAccount(accounts[0])
	event := &types.Event{
		AccountIdentifier: account.Identifier,
		Name:              "Event 1",
		Slug:              "event1",
	}
	event, _ = db.AddEvent(*event)
	eventYear := &types.EventYear{
		EventIdentifier: event.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 04, 20, 9, 0, 0, 0, time.Local),
		DaysAllowed:     1,
		RankingType:     "chip",
	}
	eventYear, _ = db.AddEventYear(*eventYear)
	res, err := db.AddResults(eventYear.Identifier, results)
	if err != nil {
		t.Fatalf("Error adding results: %v", err)
	}
	if len(res) != len(results) {
		t.Errorf("Expected %v results to be added, %v added.", len(results), len(res))
	}
	res, _ = db.GetResults(eventYear.Identifier, 0, 0)
	for _, outer := range results {
		found := false
		for _, inner := range res {
			if outer.Equals(&inner) {
				found = true
				break
			}
		}
		assert.True(t, found)
	}
	// Test the update feature of AddResults.
	results[0].Seconds = 30
	results[0].First = "Johnny"
	results[0].Last = "Cash"
	results[0].Age = 100
	results[0].Gender = "U"
	results[0].AgeGroup = "Old"
	results[0].Distance = "Too Far"
	results[0].Milliseconds = 300000000
	results[0].Segment = "Something"
	results[0].Ranking = 12
	results[0].AgeRanking = 23
	results[0].GenderRanking = 45
	results[0].Finish = false
	results[0].LocalTime = "updated-local-time"
	results[0].Division = "UpdatedDivisions!"
	results[0].DivisionRanking = 100
	res, err = db.AddResults(eventYear.Identifier, results[0:1])
	if err != nil {
		t.Fatalf("Error adding results: %v", err)
	}
	if len(res) != 1 {
		t.Errorf("Expected %v results to be added, %v added.", 1, len(res))
	}
	assert.Equal(t, results[0], res[0])
	if res[0].First != results[0].First {
		t.Errorf("Expected to find result with first name %v, found %v.", results[0].First, res[0].First)
	}
	if res[0].Last != results[0].Last {
		t.Errorf("Expected to find result with last name %v, found %v.", results[0].Last, res[0].Last)
	}
	if res[0].Age != results[0].Age {
		t.Errorf("Expected to find result with age %v, found %v.", results[0].Age, res[0].Age)
	}
	if res[0].Gender != results[0].Gender {
		t.Errorf("Expected to find result with gender %v, found %v.", results[0].Gender, res[0].Gender)
	}
	if res[0].AgeGroup != results[0].AgeGroup {
		t.Errorf("Expected to find result with age group %v, found %v.", results[0].AgeGroup, res[0].AgeGroup)
	}
	if res[0].Distance != results[0].Distance {
		t.Errorf("Expected to find result with distance %v, found %v.", results[0].Distance, res[0].Distance)
	}
	if res[0].Seconds != results[0].Seconds {
		t.Errorf("Expected to find result with seconds %v, found %v.", results[0].Seconds, res[0].Seconds)
	}
	if res[0].Milliseconds != results[0].Milliseconds {
		t.Errorf("Expected to find result with milliseconds %v, found %v.", results[0].Milliseconds, res[0].Milliseconds)
	}
	if res[0].Segment != results[0].Segment {
		t.Errorf("Expected to find result with segment %v, found %v.", results[0].Segment, res[0].Segment)
	}
	if res[0].Ranking != results[0].Ranking {
		t.Errorf("Expected to find result with ranking %v, found %v.", results[0].Ranking, res[0].Ranking)
	}
	if res[0].AgeRanking != results[0].AgeRanking {
		t.Errorf("Expected to find result with age ranking %v, found %v.", results[0].AgeRanking, res[0].AgeRanking)
	}
	if res[0].GenderRanking != results[0].GenderRanking {
		t.Errorf("Expected to find result with gender ranking %v, found %v.", results[0].GenderRanking, res[0].GenderRanking)
	}
	if res[0].Finish != results[0].Finish {
		t.Errorf("Expected to find result with finish %v, found %v.", results[0].Finish, res[0].Finish)
	}
	if res[0].Anonymous != results[0].Anonymous {
		t.Errorf("Expected to find result with anonymous %v, found %v.", results[0].Anonymous, res[0].Anonymous)
	}
	if res[0].LocalTime != results[0].LocalTime {
		t.Errorf("Expected to find result with local_time %v, found %v.", results[0].LocalTime, res[0].LocalTime)
	}
	res, _ = db.GetResults(eventYear.Identifier, 0, 0)
	if len(res) != len(results) {
		t.Errorf("Expected %v results to be added, %v added.", len(results), len(res))
	}
	// Test the update feature of AddResults. (person update, but add another result)
	results[1].Seconds = 30
	results[1].First = "Rebecca"
	results[1].Last = "Small"
	results[1].Age = 10
	results[1].Gender = "U"
	results[1].AgeGroup = "Young"
	results[1].Distance = "Not Far Enough"
	results[1].Milliseconds = 300
	results[1].Segment = "Something"
	results[1].Occurence = 12
	results[1].Ranking = 121
	results[1].AgeRanking = 231
	results[1].GenderRanking = 451
	results[1].Division = "AnotherUpdate!"
	res, err = db.AddResults(eventYear.Identifier, results[1:2])
	if err != nil {
		t.Fatalf("Error adding results: %v", err)
	}
	if len(res) != 1 {
		t.Errorf("Expected %v results to be added, %v added.", 1, len(res))
	}
	if !res[0].SamePerson(&(results[1])) {
		t.Errorf("Expected to find matching personal information. Expected %v, found %v.", results[1], res[0])
	}
	if res[0].First != results[1].First {
		t.Errorf("Expected to find result with first name %v, found %v.", results[1].First, res[0].First)
	}
	if res[0].Last != results[1].Last {
		t.Errorf("Expected to find result with last name %v, found %v.", results[1].Last, res[0].Last)
	}
	if res[0].Age != results[1].Age {
		t.Errorf("Expected to find result with age %v, found %v.", results[1].Age, res[0].Age)
	}
	if res[0].Gender != results[1].Gender {
		t.Errorf("Expected to find result with gender %v, found %v.", results[1].Gender, res[0].Gender)
	}
	if res[0].AgeGroup != results[1].AgeGroup {
		t.Errorf("Expected to find result with age group %v, found %v.", results[1].AgeGroup, res[0].AgeGroup)
	}
	if res[0].Distance != results[1].Distance {
		t.Errorf("Expected to find result with distance %v, found %v.", results[1].Distance, res[0].Distance)
	}
	if res[0].Seconds != results[1].Seconds {
		t.Errorf("Expected to find result with seconds %v, found %v.", results[1].Seconds, res[0].Seconds)
	}
	if res[0].Milliseconds != results[1].Milliseconds {
		t.Errorf("Expected to find result with milliseconds %v, found %v.", results[1].Milliseconds, res[0].Milliseconds)
	}
	if res[0].Segment != results[1].Segment {
		t.Errorf("Expected to find result with segment %v, found %v.", results[1].Segment, res[0].Segment)
	}
	if res[0].Ranking != results[1].Ranking {
		t.Errorf("Expected to find result with ranking %v, found %v.", results[1].Ranking, res[0].Ranking)
	}
	if res[0].AgeRanking != results[1].AgeRanking {
		t.Errorf("Expected to find result with age ranking %v, found %v.", results[1].AgeRanking, res[0].AgeRanking)
	}
	if res[0].GenderRanking != results[1].GenderRanking {
		t.Errorf("Expected to find result with gender ranking %v, found %v.", results[1].GenderRanking, res[0].GenderRanking)
	}
	if res[0].Finish != results[1].Finish {
		t.Errorf("Expected to find result with finish %v, found %v.", results[1].Finish, res[0].Finish)
	}
	if res[0].Anonymous != results[1].Anonymous {
		t.Errorf("Expected to find result with anonymous %v, found %v.", results[1].Anonymous, res[0].Anonymous)
	}
	res, _ = db.GetResults(eventYear.Identifier, 0, 0)
	if len(res) != (len(results) + 1) {
		t.Errorf("Expected %v results to be added, %v added.", (len(results) + 1), len(res))
	}
	// check to make sure that we actually updated the information
	// because AddResults only returns the copy that it thinks it added
	var found1 = false
	var found2 = 0
	for _, r := range res {
		if r.Equals(&results[0]) {
			found1 = true
		} else if r.SamePerson(&results[1]) {
			found2++
		}
	}
	if !found1 {
		t.Errorf("Expected to find %v %v in the results but did not.", results[0].First, results[0].Last)
	}
	if found2 < 2 {
		t.Errorf("Expected to find %v %v in the results but did not.", results[1].First, results[1].Last)
	}
	setupPageResultTests()
	_, err = db.AddResults(eventYear.Identifier, results)
	if err != nil {
		t.Fatalf("Error adding large number of results at once: %v", err)
	}
}

func TestGetLastResults(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupResultTests()
	account, _ := db.AddAccount(accounts[0])
	event := &types.Event{
		AccountIdentifier: account.Identifier,
		Name:              "Event 1",
		Slug:              "event1",
	}
	event, _ = db.AddEvent(*event)
	eventYear := &types.EventYear{
		EventIdentifier: event.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 04, 20, 9, 0, 0, 0, time.Local),
		DaysAllowed:     1,
		RankingType:     "chip",
	}
	eventYear, _ = db.AddEventYear(*eventYear)
	res, err := db.GetLastResults(eventYear.Identifier, 0, 0)
	if err != nil {
		t.Fatalf("Error getting last results: %v", err)
	}
	if len(res) != 0 {
		t.Errorf("Results not added but we've found %v results.", len(res))
	}
	db.AddResults(eventYear.Identifier, results[0:1])
	res, err = db.GetLastResults(eventYear.Identifier, 0, 0)
	if err != nil {
		t.Fatalf("Error getting last results: %v", err)
	}
	if len(res) != 1 {
		t.Errorf("Expected %v results to be added, %v added.", 1, len(res))
	}
	if res[0] != results[0] {
		t.Errorf("Expected results %+v, found %+v.", results[0], res[0])
	}
	db.AddResults(eventYear.Identifier, results)
	res, err = db.GetLastResults(eventYear.Identifier, 0, 0)
	if err != nil {
		t.Fatalf("Error getting last results: %v", err)
	}
	if len(res) != (len(results) - 1) {
		t.Errorf("Expected %v results to be added, %v added.", len(results)-1, len(res))
	}
	// Verify that we've got correct information for our results.
	found := false
	for _, result := range res {
		if result == results[0] {
			found = true
		}
	}
	if !found {
		t.Errorf("Unable to find our first result in the database. %+v", res)
	}
}

func TestGetLastResultsPage(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupPageResultTests()
	account, _ := db.AddAccount(accounts[0])
	event := &types.Event{
		AccountIdentifier: account.Identifier,
		Name:              "Event 1",
		Slug:              "event1",
	}
	event, _ = db.AddEvent(*event)
	eventYear := &types.EventYear{
		EventIdentifier: event.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 04, 20, 9, 0, 0, 0, time.Local),
		DaysAllowed:     1,
		RankingType:     "chip",
	}
	eventYear, _ = db.AddEventYear(*eventYear)
	db.AddResults(eventYear.EventIdentifier, results)
	res, err := db.GetLastResults(eventYear.EventIdentifier, 50, 0)
	if err != nil {
		t.Fatalf("Error getting first page of results: %v", err)
	}
	if len(res) != 50 {
		t.Fatalf("Expected %v results, found %v.", 50, len(res))
	}
	// these are in a weird order because of the ORDER BY part of the sql statement
	if res[0] != results[0] {
		t.Fatalf("Found %v, expected %v", res[0], results[0])
	}
	res, err = db.GetLastResults(eventYear.EventIdentifier, 50, 1)
	if err != nil {
		t.Fatalf("Error getting second page of results: %v", err)
	}
	if len(res) != 50 {
		t.Fatalf("Expected %v results, found %v.", 50, len(res))
	}
	if res[0] != results[50] {
		t.Fatalf("Found %v, expected %v", res[0], results[50])
	}
	res, err = db.GetLastResults(eventYear.EventIdentifier, 50, 7)
	if err != nil {
		t.Fatalf("Error getting second last of results: %v", err)
	}
	if len(res) != 50 {
		t.Fatalf("Expected %v results, found %v.", 50, len(res))
	}
	if res[0] != results[350] {
		t.Fatalf("Found %v, expected %v", res[0], results[350])
	}
	res, err = db.GetLastResults(eventYear.EventIdentifier, 50, 8)
	if err != nil {
		t.Fatalf("Error getting second last of results: %v", err)
	}
	if len(res) != 0 {
		t.Fatalf("Expected %v results, found %v.", 0, len(res))
	}
}

func TestGetDistanceResults(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupResultTests()
	account, _ := db.AddAccount(accounts[0])
	event := &types.Event{
		AccountIdentifier: account.Identifier,
		Name:              "Event 1",
		Slug:              "event1",
	}
	event, _ = db.AddEvent(*event)
	eventYear := &types.EventYear{
		EventIdentifier: event.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 04, 20, 9, 0, 0, 0, time.Local),
		DaysAllowed:     1,
		RankingType:     "chip",
	}
	eventYear, _ = db.AddEventYear(*eventYear)
	res, err := db.GetDistanceResults(eventYear.Identifier, "test", 0, 0)
	if err != nil {
		t.Fatalf("Error getting last results: %v", err)
	}
	if len(res) != 0 {
		t.Errorf("Results not added but we've found %v results.", len(res))
	}
	db.AddResults(eventYear.Identifier, results[0:1])
	res, err = db.GetDistanceResults(eventYear.Identifier, results[0].Distance, 0, 0)
	if err != nil {
		t.Fatalf("Error getting last results: %v", err)
	}
	if len(res) != 1 {
		t.Fatalf("Expected %v results to be added, %v added.", 1, len(res))
	}
	if res[0] != results[0] {
		t.Errorf("Expected results %+v, found %+v.", results[0], res[0])
	}
	db.AddResults(eventYear.Identifier, results)
	res, err = db.GetDistanceResults(eventYear.Identifier, results[3].Distance, 0, 0)
	if err != nil {
		t.Fatalf("Error getting last results: %v", err)
	}
	if len(res) != 1 {
		t.Errorf("Expected %v results to be added, %v added.", 1, len(res))
	}
	res, err = db.GetDistanceResults(eventYear.Identifier, results[0].Distance, 0, 0)
	if err != nil {
		t.Fatalf("Error getting last results: %v", err)
	}
	if len(res) != (len(results) - 2) {
		t.Errorf("Expected %v results to be added, %v added.", len(results)-2, len(res))
	}
	// Verify that we've got correct information for our results.
	found := false
	for _, result := range res {
		if result == results[0] {
			found = true
		}
	}
	if !found {
		t.Errorf("Unable to find our first result in the database. %+v", res)
	}
}

func TestGetDistanceResultsPage(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupPageResultTests()
	account, _ := db.AddAccount(accounts[0])
	event := &types.Event{
		AccountIdentifier: account.Identifier,
		Name:              "Event 1",
		Slug:              "event1",
	}
	event, _ = db.AddEvent(*event)
	eventYear := &types.EventYear{
		EventIdentifier: event.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 04, 20, 9, 0, 0, 0, time.Local),
		DaysAllowed:     1,
		RankingType:     "chip",
	}
	eventYear, _ = db.AddEventYear(*eventYear)
	for i := 0; i < len(results); i += 10 {
		_, err = db.AddResults(eventYear.EventIdentifier, results[i:i+10])
		if err != nil {
			t.Fatalf("Something went wrong trying to add results: %v", err)
		}
	}
	// every distance
	res, err := db.GetDistanceResults(eventYear.EventIdentifier, "", 50, 0)
	if err != nil {
		t.Fatalf("Error getting first page of results: %v", err)
	}
	if len(res) != 50 {
		t.Fatalf("Expected %v results, found %v.", 50, len(res))
	}
	if res[0] != results[0] {
		t.Fatalf("Found %v, expected %v", res[0].First, results[0].First)
	}
	res, err = db.GetDistanceResults(eventYear.EventIdentifier, "", 50, 1)
	if err != nil {
		t.Fatalf("Error getting second page of results: %v", err)
	}
	if len(res) != 50 {
		t.Fatalf("Expected %v results, found %v.", 50, len(res))
	}
	if res[0] != results[50] {
		t.Fatalf("Found %v, expected %v", res[0], results[50])
	}
	// for this one, this should return the same as GetResults
	res, err = db.GetDistanceResults(eventYear.EventIdentifier, "", 50, 7)
	if err != nil {
		t.Fatalf("Error getting second last of results: %v", err)
	}
	if len(res) != 50 {
		t.Fatalf("Expected %v results, found %v.", 50, len(res))
	}
	if res[0] != results[350] {
		t.Fatalf("Found %v, expected %v", res[0], results[350])
	}
	res, err = db.GetDistanceResults(eventYear.EventIdentifier, "", 50, 8)
	if err != nil {
		t.Fatalf("Error getting second last of results: %v", err)
	}
	if len(res) != 0 {
		t.Fatalf("Expected %v results, found %v.", 0, len(res))
	}
	// just one distance
	res, err = db.GetDistanceResults(eventYear.EventIdentifier, "1 Mile", 50, 0)
	if err != nil {
		t.Fatalf("Error getting first page of results: %v", err)
	}
	if len(res) != 50 {
		t.Fatalf("Expected %v results, found %v.", 50, len(res))
	}
	if res[0] != results[0] {
		t.Fatalf("Found %v, expected %v", res[0].First, results[0].First)
	}
	res, err = db.GetDistanceResults(eventYear.EventIdentifier, "1 Mile", 50, 1)
	if err != nil {
		t.Fatalf("Error getting second page of results: %v", err)
	}
	if len(res) != 50 {
		t.Fatalf("Expected %v results, found %v.", 50, len(res))
	}
	if res[0] != results[50] {
		t.Fatalf("Found %v, expected %v", res[0], results[50])
	}
	// this one ignores the last 100 entries
	res, err = db.GetDistanceResults(eventYear.EventIdentifier, "1 Mile", 50, 5)
	if err != nil {
		t.Fatalf("Error getting second last of results: %v", err)
	}
	if len(res) != 50 {
		t.Fatalf("Expected %v results, found %v.", 50, len(res))
	}
	if res[0] != results[250] {
		t.Fatalf("Found %v, expected %v", res[0], results[250])
	}
	res, err = db.GetDistanceResults(eventYear.EventIdentifier, "1 Mile", 50, 6)
	if err != nil {
		t.Fatalf("Error getting second last of results: %v", err)
	}
	if len(res) != 0 {
		t.Fatalf("Expected %v results, found %v.", 0, len(res))
	}
}

func TestGetAllDistanceResults(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupResultTests()
	account, _ := db.AddAccount(accounts[0])
	event := &types.Event{
		AccountIdentifier: account.Identifier,
		Name:              "Event 1",
		Slug:              "event1",
	}
	event, _ = db.AddEvent(*event)
	eventYear := &types.EventYear{
		EventIdentifier: event.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 04, 20, 9, 0, 0, 0, time.Local),
		DaysAllowed:     1,
		RankingType:     "chip",
	}
	eventYear, _ = db.AddEventYear(*eventYear)
	res, err := db.GetAllDistanceResults(eventYear.Identifier, "test", 0, 0)
	if err != nil {
		t.Fatalf("Error getting last results: %v", err)
	}
	if len(res) != 0 {
		t.Errorf("Results not added but we've found %v results.", len(res))
	}
	db.AddResults(eventYear.Identifier, results[0:1])
	res, err = db.GetAllDistanceResults(eventYear.Identifier, results[0].Distance, 0, 0)
	if err != nil {
		t.Fatalf("Error getting last results: %v", err)
	}
	if len(res) != 1 {
		t.Fatalf("Expected %v results to be added, %v added.", 1, len(res))
	}
	if res[0] != results[0] {
		t.Errorf("Expected results %+v, found %+v.", results[0], res[0])
	}
	db.AddResults(eventYear.Identifier, results)
	res, err = db.GetAllDistanceResults(eventYear.Identifier, results[3].Distance, 0, 0)
	if err != nil {
		t.Fatalf("Error getting last results: %v", err)
	}
	if len(res) != 2 {
		t.Errorf("Expected %v results to be added, %v added.", 2, len(res))
	}
	res, err = db.GetAllDistanceResults(eventYear.Identifier, results[0].Distance, 0, 0)
	if err != nil {
		t.Fatalf("Error getting last results: %v", err)
	}
	if len(res) != (len(results) - 2) {
		t.Errorf("Expected %v results to be added, %v added.", len(results)-2, len(res))
	}
	// Verify that we've got correct information for our results.
	found := false
	for _, result := range res {
		if result == results[0] {
			found = true
		}
	}
	if !found {
		t.Errorf("Unable to find our first result in the database. %+v", res)
	}
}

func TestGetAllDistanceResultsPage(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupPageResultTests()
	account, _ := db.AddAccount(accounts[0])
	event := &types.Event{
		AccountIdentifier: account.Identifier,
		Name:              "Event 1",
		Slug:              "event1",
	}
	event, _ = db.AddEvent(*event)
	eventYear := &types.EventYear{
		EventIdentifier: event.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 04, 20, 9, 0, 0, 0, time.Local),
		DaysAllowed:     1,
		RankingType:     "chip",
	}
	eventYear, _ = db.AddEventYear(*eventYear)
	for i := 0; i < len(results); i += 10 {
		_, err = db.AddResults(eventYear.EventIdentifier, results[i:i+10])
		if err != nil {
			t.Fatalf("Something went wrong trying to add results: %v", err)
		}
	}
	// every distance
	res, err := db.GetAllDistanceResults(eventYear.EventIdentifier, "", 50, 0)
	if err != nil {
		t.Fatalf("Error getting first page of results: %v", err)
	}
	if len(res) != 50 {
		t.Fatalf("Expected %v results, found %v.", 50, len(res))
	}
	if res[0] != results[400] {
		t.Fatalf("Found %v, expected %v", res[0], results[400])
	}
	res, err = db.GetAllDistanceResults(eventYear.EventIdentifier, "", 50, 1)
	if err != nil {
		t.Fatalf("Error getting second page of results: %v", err)
	}
	if len(res) != 50 {
		t.Fatalf("Expected %v results, found %v.", 50, len(res))
	}
	if res[0] != results[450] {
		t.Fatalf("Found %v, expected %v", res[0], results[50])
	}
	// for this one, this should return the same as GetResults
	res, err = db.GetAllDistanceResults(eventYear.EventIdentifier, "", 50, 7)
	if err != nil {
		t.Fatalf("Error getting second last of results: %v", err)
	}
	if len(res) != 50 {
		t.Fatalf("Expected %v results, found %v.", 50, len(res))
	}
	if res[0] != results[150] {
		t.Fatalf("Found %v, expected %v", res[0], results[150])
	}
	res, err = db.GetAllDistanceResults(eventYear.EventIdentifier, "", 50, 12)
	if err != nil {
		t.Fatalf("Error getting second last of results: %v", err)
	}
	if len(res) != 0 {
		t.Fatalf("Expected %v results, found %v.", 0, len(res))
	}
	// just one distance
	res, err = db.GetAllDistanceResults(eventYear.EventIdentifier, "1 Mile", 50, 0)
	if err != nil {
		t.Fatalf("Error getting first page of results: %v", err)
	}
	if len(res) != 50 {
		t.Fatalf("Expected %v results, found %v.", 50, len(res))
	}
	if res[0] != results[400] {
		t.Fatalf("Found %v, expected %v", res[400], results[400])
	}
	res, err = db.GetAllDistanceResults(eventYear.EventIdentifier, "1 Mile", 50, 1)
	if err != nil {
		t.Fatalf("Error getting second page of results: %v", err)
	}
	if len(res) != 50 {
		t.Fatalf("Expected %v results, found %v.", 50, len(res))
	}
	if res[0] != results[450] {
		t.Fatalf("Found %v, expected %v", res[0], results[450])
	}
	// this one ignores the last 100 entries
	res, err = db.GetAllDistanceResults(eventYear.EventIdentifier, "1 Mile", 50, 5)
	if err != nil {
		t.Fatalf("Error getting second last of results: %v", err)
	}
	if len(res) != 50 {
		t.Fatalf("Expected %v results, found %v.", 50, len(res))
	}
	if res[0] != results[50] {
		t.Fatalf("Found %v, expected %v", res[0], results[50])
	}
	res, err = db.GetAllDistanceResults(eventYear.EventIdentifier, "1 Mile", 50, 10)
	if err != nil {
		t.Fatalf("Error getting second last of results: %v", err)
	}
	if len(res) != 0 {
		t.Fatalf("Expected %v results, found %v.", 0, len(res))
	}
}

func TestGetFinishResults(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupResultTests()
	account, _ := db.AddAccount(accounts[0])
	event := &types.Event{
		AccountIdentifier: account.Identifier,
		Name:              "Event 1",
		Slug:              "event1",
	}
	event, _ = db.AddEvent(*event)
	eventYear := &types.EventYear{
		EventIdentifier: event.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 04, 20, 9, 0, 0, 0, time.Local),
		DaysAllowed:     1,
		RankingType:     "chip",
	}
	eventYear, _ = db.AddEventYear(*eventYear)
	res, err := db.GetFinishResults(eventYear.Identifier, "test", 0, 0)
	if err != nil {
		t.Fatalf("Error getting finish results (1): %v", err)
	}
	if len(res) != 0 {
		t.Errorf("Results not added but we've found %v results.", len(res))
	}
	db.AddResults(eventYear.Identifier, results[0:1])
	res, err = db.GetFinishResults(eventYear.Identifier, "", 0, 0)
	if err != nil {
		t.Fatalf("Error getting finish results (2): %v", err)
	}
	if len(res) != 0 {
		t.Fatalf("Expected %v results to be added, %v added.", 0, len(res))
	}
	db.AddResults(eventYear.Identifier, results[1:2])
	res, err = db.GetFinishResults(eventYear.Identifier, "", 0, 0)
	if err != nil {
		t.Fatalf("Error getting finish results (3): %v", err)
	}
	if len(res) != 1 {
		t.Fatalf("Expected %v results to be added, %v added.", 1, len(res))
	}
	if res[0] != results[1] {
		t.Errorf("Expected results %+v, found %+v.", results[0], res[0])
	}
	db.AddResults(eventYear.Identifier, results)
	res, err = db.GetFinishResults(eventYear.Identifier, results[0].Distance, 0, 0)
	if err != nil {
		t.Fatalf("Error getting finish results (4): %v", err)
	}
	if len(res) != (len(results) - 3) {
		t.Errorf("Expected %v results to be added, %v added.", len(results)-3, len(res))
	}
	db.AddResults(eventYear.Identifier, results)
	res, err = db.GetFinishResults(eventYear.Identifier, "", 0, 0)
	if err != nil {
		t.Fatalf("Error getting finish results (5): %v", err)
	}
	if len(res) != (len(results) - 2) {
		t.Errorf("Expected %v results to be added, %v added.", len(results)-2, len(res))
	}
	// Verify that we've got correct information for our results.
	found := false
	for _, result := range res {
		if result == results[1] {
			found = true
		}
	}
	if !found {
		t.Errorf("Unable to find our first result in the database. %+v", res)
	}
}

func TestGetFinishResultsPage(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupPageResultTests()
	account, _ := db.AddAccount(accounts[0])
	event := &types.Event{
		AccountIdentifier: account.Identifier,
		Name:              "Event 1",
		Slug:              "event1",
	}
	event, _ = db.AddEvent(*event)
	eventYear := &types.EventYear{
		EventIdentifier: event.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 04, 20, 9, 0, 0, 0, time.Local),
		DaysAllowed:     1,
		RankingType:     "chip",
	}
	eventYear, _ = db.AddEventYear(*eventYear)
	for i := 0; i < len(results); i += 10 {
		_, err = db.AddResults(eventYear.EventIdentifier, results[i:i+10])
		if err != nil {
			t.Fatalf("Something went wrong trying to add results: %v", err)
		}
	}
	// every distance
	res, err := db.GetFinishResults(eventYear.EventIdentifier, "", 50, 0)
	if err != nil {
		t.Fatalf("Error getting first page of results: %v", err)
	}
	if len(res) != 50 {
		t.Fatalf("Expected %v results, found %v.", 50, len(res))
	}
	if res[0] != results[0] {
		t.Fatalf("Found %v, expected %v.", res[0].First, results[0].First)
	}
	res, err = db.GetFinishResults(eventYear.EventIdentifier, "", 50, 1)
	if err != nil {
		t.Fatalf("Error getting second page of results: %v", err)
	}
	if len(res) != 50 {
		t.Fatalf("Expected %v results, found %v.", 50, len(res))
	}
	if res[0] != results[50] {
		t.Fatalf("Found %v, expected %v.", res[0], results[50])
	}
	// get last page
	res, err = db.GetFinishResults(eventYear.EventIdentifier, "", 50, 5)
	if err != nil {
		t.Fatalf("Error getting second last of results: %v", err)
	}
	if len(res) != 50 {
		t.Fatalf("Expected %v results, found %v.", 50, len(res))
	}
	// there are 2 pages between that we don't get because they're not finish times, thus *1
	if res[0] != results[350] {
		t.Fatalf("Found %v, expected %v.", res[0], results[350])
	}
	res, err = db.GetFinishResults(eventYear.EventIdentifier, "", 50, 6)
	if err != nil {
		t.Fatalf("Error getting second last of results: %v", err)
	}
	if len(res) != 0 {
		t.Fatalf("Expected %v results, found %v.", 0, len(res))
	}
	// just one distance
	res, err = db.GetFinishResults(eventYear.EventIdentifier, "1 Mile", 50, 0)
	if err != nil {
		t.Fatalf("Error getting first page of results: %v", err)
	}
	if len(res) != 50 {
		t.Fatalf("Expected %v results, found %v.", 50, len(res))
	}
	if res[0] != results[0] {
		t.Fatalf("Found %v, expected %v.", res[0].First, results[0].First)
	}
	res, err = db.GetFinishResults(eventYear.EventIdentifier, "1 Mile", 50, 1)
	if err != nil {
		t.Fatalf("Error getting second page of results: %v", err)
	}
	if len(res) != 50 {
		t.Fatalf("Expected %v results, found %v.", 50, len(res))
	}
	if res[0] != results[50] {
		t.Fatalf("Found %v, expected %v.", res[0], results[50])
	}
	res, err = db.GetFinishResults(eventYear.EventIdentifier, "1 Mile", 50, 3)
	if err != nil {
		t.Fatalf("Error getting second last of results: %v", err)
	}
	if len(res) != 50 {
		t.Fatalf("Expected %v results, found %v.", 50, len(res))
	}
	// unlike above, this ignores all of the last results which are 2 Mile not 1 Mile distances
	if res[0] != results[150] {
		t.Fatalf("Found %v, expected %v.", res[0], results[150])
	}
	res, err = db.GetFinishResults(eventYear.EventIdentifier, "1 Mile", 50, 4)
	if err != nil {
		t.Fatalf("Error getting second last of results: %v", err)
	}
	if len(res) != 0 {
		t.Fatalf("Expected %v results, found %v.", 0, len(res))
	}
}

func TestGetResults(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupResultTests()
	account, _ := db.AddAccount(accounts[0])
	event := &types.Event{
		AccountIdentifier: account.Identifier,
		Name:              "Event 1",
		Slug:              "event1",
	}
	event, _ = db.AddEvent(*event)
	eventYear := &types.EventYear{
		EventIdentifier: event.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 04, 20, 9, 0, 0, 0, time.Local),
		DaysAllowed:     1,
		RankingType:     "chip",
	}
	eventYear, _ = db.AddEventYear(*eventYear)
	res, err := db.GetResults(eventYear.Identifier, 0, 0)
	if err != nil {
		t.Fatalf("Error getting results: %v", err)
	}
	if len(res) != 0 {
		t.Errorf("Results not added but we've found %v results.", len(res))
	}
	db.AddResults(eventYear.Identifier, results[0:1])
	res, err = db.GetResults(eventYear.Identifier, 0, 0)
	if err != nil {
		t.Fatalf("Error getting results: %v", err)
	}
	if len(res) != 1 {
		t.Errorf("Expected %v results to be added, %v added.", 1, len(res))
	}
	if res[0] != results[0] {
		t.Errorf("Expected results %+v, found %+v.", results[0], res[0])
	}
	db.AddResults(eventYear.Identifier, results)
	res, err = db.GetResults(eventYear.Identifier, 0, 0)
	if err != nil {
		t.Fatalf("Error getting results: %v", err)
	}
	if len(res) != len(results) {
		t.Errorf("Expected %v results to be added, %v added.", len(results), len(res))
	}
	// Verify that we've got correct information for our results.
	found := false
	for _, result := range res {
		if result == results[0] {
			found = true
		}
	}
	if !found {
		t.Errorf("Unable to find our first result in the database. %+v", res)
	}
}

func TestGetResultsPage(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupPageResultTests()
	account, _ := db.AddAccount(accounts[0])
	event := &types.Event{
		AccountIdentifier: account.Identifier,
		Name:              "Event 1",
		Slug:              "event1",
	}
	event, _ = db.AddEvent(*event)
	eventYear := &types.EventYear{
		EventIdentifier: event.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 04, 20, 9, 0, 0, 0, time.Local),
		DaysAllowed:     1,
		RankingType:     "chip",
	}
	eventYear, _ = db.AddEventYear(*eventYear)
	for i := 0; i < len(results); i += 10 {
		_, err = db.AddResults(eventYear.EventIdentifier, results[i:i+10])
		if err != nil {
			t.Fatalf("Something went wrong trying to add results: %v", err)
		}
	}
	res, err := db.GetResults(eventYear.EventIdentifier, 50, 0)
	if err != nil {
		t.Fatalf("Error getting first page of results: %v", err)
	}
	if len(res) != 50 {
		t.Fatalf("Expected %v results, found %v.", 50, len(res))
	}
	// these are in a weird order because of the ORDER BY part of the sql statement
	if res[0] != results[400] {
		t.Fatalf("Found %v, expected %v", res[0], results[400])
	}
	res, err = db.GetResults(eventYear.EventIdentifier, 50, 1)
	if err != nil {
		t.Fatalf("Error getting second page of results: %v", err)
	}
	if len(res) != 50 {
		t.Fatalf("Expected %v results, found %v.", 50, len(res))
	}
	if res[0] != results[450] {
		t.Fatalf("Found %v, expected %v", res[0], results[450])
	}
	res, err = db.GetResults(eventYear.EventIdentifier, 50, len(results)/50-1)
	if err != nil {
		t.Fatalf("Error getting second last of results: %v", err)
	}
	if len(res) != 50 {
		t.Fatalf("Expected %v results, found %v.", 50, len(res))
	}
	if res[0] != results[350] {
		t.Fatalf("Found %v, expected %v", res[0], results[350])
	}
	res, err = db.GetResults(eventYear.EventIdentifier, 50, len(results)/50)
	if err != nil {
		t.Fatalf("Error getting second last of results: %v", err)
	}
	if len(res) != 0 {
		t.Fatalf("Expected %v results, found %v.", 0, len(res))
	}
}

func TestPageNoLimit(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupPageResultTests()
	account, _ := db.AddAccount(accounts[0])
	event := &types.Event{
		AccountIdentifier: account.Identifier,
		Name:              "Event 1",
		Slug:              "event1",
	}
	event, _ = db.AddEvent(*event)
	eventYear := &types.EventYear{
		EventIdentifier: event.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 04, 20, 9, 0, 0, 0, time.Local),
		DaysAllowed:     1,
		RankingType:     "chip",
	}
	eventYear, _ = db.AddEventYear(*eventYear)
	db.AddResults(eventYear.EventIdentifier, results)
	res, err := db.GetResults(eventYear.EventIdentifier, 0, 50)
	if err != nil {
		t.Fatalf("Error getting first page of results: %v", err)
	}
	if len(res) != len(results) {
		t.Fatalf("Expected %v results, found %v.", len(results), len(res))
	}
	res, err = db.GetDistanceResults(eventYear.EventIdentifier, "", 0, 50)
	if err != nil {
		t.Fatalf("Error getting first page of results: %v", err)
	}
	if len(res) != len(results)-200 {
		t.Fatalf("Expected %v results, found %v.", len(results)-200, len(res))
	}
	res, err = db.GetDistanceResults(eventYear.EventIdentifier, "1 Mile", 0, 50)
	if err != nil {
		t.Fatalf("Error getting first page of results: %v", err)
	}
	if len(res) != len(results)-300 {
		t.Fatalf("Expected %v results, found %v.", len(results)-300, len(res))
	}
	res, err = db.GetFinishResults(eventYear.EventIdentifier, "", 0, 50)
	if err != nil {
		t.Fatalf("Error getting first page of results: %v", err)
	}
	if len(res) != len(results)-300 {
		t.Fatalf("Expected %v results, found %v.", len(results)-300, len(res))
	}
	res, err = db.GetFinishResults(eventYear.EventIdentifier, "1 Mile", 0, 50)
	if err != nil {
		t.Fatalf("Error getting first page of results: %v", err)
	}
	if len(res) != len(results)-400 {
		t.Fatalf("Expected %v results, found %v.", len(results)-400, len(res))
	}
	res, err = db.GetLastResults(eventYear.EventIdentifier, 0, 50)
	if err != nil {
		t.Fatalf("Error getting first page of results: %v", err)
	}
	if len(res) != len(results)-200 {
		t.Fatalf("Expected %v results, found %v.", len(results)-200, len(res))
	}
}

func TestDeleteResults(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupResultTests()
	account, _ := db.AddAccount(accounts[0])
	event := &types.Event{
		AccountIdentifier: account.Identifier,
		Name:              "Event 1",
		Slug:              "event1",
	}
	event, _ = db.AddEvent(*event)
	eventYear := &types.EventYear{
		EventIdentifier: event.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 04, 20, 9, 0, 0, 0, time.Local),
		DaysAllowed:     1,
		RankingType:     "chip",
	}
	eventYear2 := &types.EventYear{
		EventIdentifier: event.Identifier,
		Year:            "2022",
		DateTime:        time.Date(2022, 04, 20, 9, 0, 0, 0, time.Local),
		DaysAllowed:     1,
		RankingType:     "chip",
	}
	eventYear, _ = db.AddEventYear(*eventYear)
	eventYear2, _ = db.AddEventYear(*eventYear2)
	db.AddResults(eventYear.Identifier, results)
	db.AddResults(eventYear2.Identifier, results)
	count, err := db.DeleteResults(eventYear.Identifier, results[1:2])
	if assert.Nil(t, err) {
		assert.Equal(t, int64(1), count)
	}
	res, _ := db.GetResults(eventYear.Identifier, 0, 0)
	if len(res) != (len(results) - 1) {
		t.Errorf("Expected %v results after delete but found %v.", (len(results) - 1), len(res))
	}
	found := false
	for _, result := range res {
		if result == results[1] {
			found = true
		}
	}
	if found {
		t.Errorf("Found deleted result.")
	}
}

func TestDeleteEventResults(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupResultTests()
	account, _ := db.AddAccount(accounts[0])
	event := &types.Event{
		AccountIdentifier: account.Identifier,
		Name:              "Event 1",
		Slug:              "event1",
	}
	event2 := &types.Event{
		AccountIdentifier: account.Identifier,
		Name:              "Event 2",
		Slug:              "event2",
	}
	event, _ = db.AddEvent(*event)
	event2, _ = db.AddEvent(*event2)
	eventYear := &types.EventYear{
		EventIdentifier: event.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 04, 20, 9, 0, 0, 0, time.Local),
		DaysAllowed:     1,
		RankingType:     "chip",
	}
	eventYear2 := &types.EventYear{
		EventIdentifier: event2.Identifier,
		Year:            "2022",
		DateTime:        time.Date(2022, 04, 20, 9, 0, 0, 0, time.Local),
		DaysAllowed:     1,
		RankingType:     "chip",
	}
	eventYear, _ = db.AddEventYear(*eventYear)
	eventYear2, _ = db.AddEventYear(*eventYear2)
	db.AddResults(eventYear.Identifier, results)
	db.AddResults(eventYear2.Identifier, results)
	count, err := db.DeleteEventResults(eventYear.Identifier)
	if err != nil {
		t.Fatalf("Error deleting specific results: %v", err)
	}
	if (count) != int64(len(results)) {
		t.Errorf("Expected to find out %v results were deleted, %v were deleted.", len(results), count)
	}
	res, _ := db.GetResults(eventYear.Identifier, 0, 0)
	if len(res) != 0 {
		t.Errorf("Expected %v results after delete but found %v.", 0, len(res))
	}
	res, _ = db.GetResults(eventYear2.Identifier, 0, 0)
	if len(res) == 0 {
		t.Error("Expected to find results after delete but found none.")
	}
}

func TestDeleteDistanceResults(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupResultTests()
	account, _ := db.AddAccount(accounts[0])
	event := &types.Event{
		AccountIdentifier: account.Identifier,
		Name:              "Event 1",
		Slug:              "event1",
	}
	event2 := &types.Event{
		AccountIdentifier: account.Identifier,
		Name:              "Event 2",
		Slug:              "event2",
	}
	event, _ = db.AddEvent(*event)
	event2, _ = db.AddEvent(*event2)
	eventYear := &types.EventYear{
		EventIdentifier: event.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 04, 20, 9, 0, 0, 0, time.Local),
		DaysAllowed:     1,
		RankingType:     "chip",
	}
	eventYear2 := &types.EventYear{
		EventIdentifier: event2.Identifier,
		Year:            "2022",
		DateTime:        time.Date(2022, 04, 20, 9, 0, 0, 0, time.Local),
		DaysAllowed:     1,
		RankingType:     "chip",
	}
	eventYear, _ = db.AddEventYear(*eventYear)
	eventYear2, _ = db.AddEventYear(*eventYear2)
	db.AddResults(eventYear.Identifier, results)
	db.AddResults(eventYear2.Identifier, results)
	count, err := db.DeleteDistanceResults(eventYear.Identifier, results[0].Distance)
	if assert.Nil(t, err) {
		assert.Equal(t, int64(3), count)
		res, _ := db.GetDistanceResults(eventYear.Identifier, results[0].Distance, 0, 0)
		assert.Equal(t, 0, len(res))
		res, _ = db.GetResults(eventYear.Identifier, 0, 0)
		assert.Equal(t, 2, len(res))
		res, _ = db.GetResults(eventYear2.Identifier, 0, 0)
		assert.Equal(t, len(results), len(res))
	}
	count, err = db.DeleteDistanceResults(eventYear2.Identifier, results[4].Distance)
	if assert.Nil(t, err) {
		assert.Equal(t, int64(2), count)
		res, _ := db.GetDistanceResults(eventYear2.Identifier, results[4].Distance, 0, 0)
		assert.Equal(t, 0, len(res))
		res, _ = db.GetResults(eventYear2.Identifier, 0, 0)
		assert.Equal(t, 3, len(res))
	}
}

func TestGetBibResults(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupResultTests()
	account, _ := db.AddAccount(accounts[0])
	event := &types.Event{
		AccountIdentifier: account.Identifier,
		Name:              "Event 1",
		Slug:              "event1",
	}
	event, _ = db.AddEvent(*event)
	eventYear := &types.EventYear{
		EventIdentifier: event.Identifier,
		Year:            "2021",
		DateTime:        time.Date(2021, 04, 20, 9, 0, 0, 0, time.Local),
		DaysAllowed:     1,
		RankingType:     "chip",
	}
	eventYear, _ = db.AddEventYear(*eventYear)
	lastIX := len(results) - 1
	res, err := db.GetBibResults(eventYear.Identifier, results[lastIX].Bib)
	if err != nil {
		t.Fatalf("Error getting bib results: %v", err)
	}
	if len(res) != 0 {
		t.Errorf("Expected %v results to be added, %v added.", 0, len(res))
	}
	db.AddResults(eventYear.Identifier, results[0:lastIX])
	res, err = db.GetBibResults(eventYear.Identifier, results[lastIX].Bib)
	if err != nil {
		t.Fatalf("Error getting bib results: %v", err)
	}
	if len(res) != 1 {
		t.Errorf("Expected %v results to be added, %v added.", 1, len(res))
	}
	db.AddResults(eventYear.Identifier, results)
	res, err = db.GetBibResults(eventYear.Identifier, results[lastIX].Bib)
	if err != nil {
		t.Fatalf("Error getting bib results: %v", err)
	}
	if len(res) != 2 {
		t.Errorf("Expected %v results to be added, %v added.", 2, len(res))
	}
	// Verify that we've got correct information for our results.
	found := false
	for _, result := range res {
		if result == results[lastIX] {
			found = true
		}
	}
	if !found {
		t.Errorf("Unable to find our first result in the database. %+v", res)
	}
}

func TestBadDatabaseResult(t *testing.T) {
	db := badTestSetup(t)
	_, err := db.GetResults(0, 0, 0)
	if err == nil {
		t.Fatalf("Expected error getting results by event year.")
	}
	_, err = db.GetLastResults(0, 0, 0)
	if err == nil {
		t.Fatalf("Expected error getting last results by event year.")
	}
	_, err = db.GetFinishResults(0, "", 0, 0)
	if err == nil {
		t.Fatalf("Expected error getting finish results by event year.")
	}
	_, err = db.GetDistanceResults(0, "", 0, 0)
	if err == nil {
		t.Fatalf("Expected error getting distance results by event year.")
	}
	_, err = db.GetBibResults(0, "fake bib")
	if err == nil {
		t.Fatalf("Expected error getting results by event year and bib.")
	}
	_, err = db.DeleteResults(0, make([]types.Result, 0))
	if err == nil {
		t.Fatalf("Expected error deleting results.")
	}
	_, err = db.DeleteEventResults(0)
	if err == nil {
		t.Fatalf("Expected error deleting event year results.")
	}
	_, err = db.DeleteDistanceResults(0, "")
	if err == nil {
		t.Fatalf("Expected error deleting event year & results.")
	}
	_, err = db.AddResults(0, make([]types.Result, 0))
	if err == nil {
		t.Fatalf("Expected error adding results.")
	}
}

func TestNoDatabaseResult(t *testing.T) {
	db := Postgres{}
	_, err := db.GetResults(0, 0, 0)
	if err == nil {
		t.Fatalf("Expected error getting results by event year.")
	}
	_, err = db.GetLastResults(0, 0, 0)
	if err == nil {
		t.Fatalf("Expected error getting last results by event year.")
	}
	_, err = db.GetFinishResults(0, "", 0, 0)
	if err == nil {
		t.Fatalf("Expected error getting finish results by event year.")
	}
	_, err = db.GetDistanceResults(0, "", 0, 0)
	if err == nil {
		t.Fatalf("Expected error getting distance results by event year.")
	}
	_, err = db.GetBibResults(0, "fake bib")
	if err == nil {
		t.Fatalf("Expected error getting results by event year and bib.")
	}
	_, err = db.DeleteResults(0, make([]types.Result, 0))
	if err == nil {
		t.Fatalf("Expected error deleting results.")
	}
	_, err = db.DeleteEventResults(0)
	if err == nil {
		t.Fatalf("Expected error deleting event year results.")
	}
	_, err = db.DeleteDistanceResults(0, "")
	if err == nil {
		t.Fatalf("Expected error deleting event year & results.")
	}
	_, err = db.AddResults(0, make([]types.Result, 0))
	if err == nil {
		t.Fatalf("Expected error adding results.")
	}
}

// A split and a finish in the same second are each one result, not two of both.
func TestLastResultsWithTheSameTime(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	account, err := db.AddAccount(types.Account{Name: "John Smith", Email: "sametime@test.com", Type: "admin"})
	if err != nil {
		t.Fatalf("Error adding account: %v", err)
	}
	event, err := db.AddEvent(types.Event{AccountIdentifier: account.Identifier, Name: "Same Time", Slug: "same-time", Type: "distance"})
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
	result := func(segment string, seconds int) types.Result {
		return types.Result{PersonId: "1", Bib: "1", First: "Ann", Last: "Runner", Distance: "5K", Seconds: seconds, Segment: segment, Location: segment, Occurence: 1}
	}
	_, err = db.AddResults(year.Identifier, []types.Result{result("Mile 1", 480), result("Mile 3", 1500), result("Finish", 1500)})
	if err != nil {
		t.Fatalf("Error adding results: %v", err)
	}
	for _, distance := range []string{"", "5K"} {
		for _, limit := range []int{0, 10} {
			results, err := db.GetDistanceResults(year.Identifier, distance, limit, 0)
			if err != nil {
				t.Fatalf("Error getting results: %v", err)
			}
			if len(results) != 3 {
				t.Errorf("Found %d results for distance %q with limit %d, expected 3: %+v", len(results), distance, limit, results)
			}
		}
	}
}

// bibTestYear adds an event year for the tests below.
func bibTestYear(t *testing.T, db *Postgres, slug string) int64 {
	account, err := db.AddAccount(types.Account{Name: "John Smith", Email: slug + "@test.com", Type: "admin"})
	if err != nil {
		t.Fatalf("Error adding account: %v", err)
	}
	event, err := db.AddEvent(types.Event{AccountIdentifier: account.Identifier, Name: slug, Slug: slug, Type: "distance"})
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
	return year.Identifier
}

// People can be given a different bib after their results are up, or trade with someone.
func TestAddResultsWithChangedBibs(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	year := bibTestYear(t, db, "changed-bibs")
	result := func(id, bib, first string, seconds int) types.Result {
		return types.Result{PersonId: id, Bib: bib, First: first, Last: "Runner", Distance: "5K", Seconds: seconds, Segment: "Finish", Location: "Finish", Occurence: 1, Finish: true}
	}
	uploads := [][]types.Result{
		{result("a", "1", "Ann", 1000), result("b", "2", "Bob", 1100), result("c", "3", "Cy", 1200)},
		// Ann and Bob trade, and Cy gets a new one
		{result("a", "2", "Ann", 1001), result("b", "1", "Bob", 1101), result("c", "4", "Cy", 1201)},
	}
	for _, upload := range uploads {
		if _, err = db.AddResults(year, upload); err != nil {
			t.Fatalf("Error adding results: %v", err)
		}
		results, err := db.GetResults(year, 0, 0)
		if err != nil {
			t.Fatalf("Error getting results: %v", err)
		}
		if len(results) != len(upload) {
			t.Fatalf("Found %d results, expected %d: %+v", len(results), len(upload), results)
		}
		for i := range upload {
			if results[i].First != upload[i].First || results[i].Bib != upload[i].Bib || results[i].Seconds != upload[i].Seconds {
				t.Errorf("Found %s with bib %s and %d seconds, expected %s with bib %s and %d.",
					results[i].First, results[i].Bib, results[i].Seconds, upload[i].First, upload[i].Bib, upload[i].Seconds)
			}
		}
	}
}

// Two people can end up with the same bib, and each keeps their own results.
func TestAddResultsWithASharedBib(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	year := bibTestYear(t, db, "shared-bib")
	upload := []types.Result{
		{PersonId: "a", Bib: "1", First: "Ann", Last: "Runner", Distance: "5K", Seconds: 1000, Segment: "Finish", Location: "Finish", Occurence: 1, Finish: true},
		{PersonId: "b", Bib: "1", First: "Bob", Last: "Runner", Distance: "5K", Seconds: 1100, Segment: "Finish", Location: "Finish", Occurence: 1, Finish: true},
	}
	// the second time nothing's changed
	for i := 0; i < 2; i++ {
		if _, err = db.AddResults(year, upload); err != nil {
			t.Fatalf("Error adding results: %v", err)
		}
		results, err := db.GetResults(year, 0, 0)
		if err != nil {
			t.Fatalf("Error getting results: %v", err)
		}
		if len(results) != 2 || results[0].First != "Ann" || results[1].First != "Bob" {
			t.Errorf("Expected a result for Ann then one for Bob, found %+v", results)
		}
	}
}

// Paging through people with the same time gives everyone once.
func TestResultPagesWithTheSameTime(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	year := bibTestYear(t, db, "tied-pages")
	upload := make([]types.Result, 0)
	for i := 0; i < 30; i++ {
		id := fmt.Sprint(i)
		upload = append(upload, types.Result{PersonId: id, Bib: id, First: "Ann", Last: id, Distance: "5K", Seconds: 1000, Milliseconds: 30 - i, Segment: "Finish", Location: "Finish", Occurence: 1, Finish: true})
	}
	if _, err = db.AddResults(year, upload); err != nil {
		t.Fatalf("Error adding results: %v", err)
	}
	expected := 29
	for page := 0; page < 3; page++ {
		results, err := db.GetFinishResults(year, "", 10, page)
		if err != nil {
			t.Fatalf("Error getting results: %v", err)
		}
		for _, result := range results {
			if result.Bib != fmt.Sprint(expected) {
				t.Errorf("Found bib %s on page %d, expected %d.", result.Bib, page, expected)
			}
			expected--
		}
	}
	if expected != -1 {
		t.Errorf("Not everyone was on a page, %d left.", expected+1)
	}
}

func TestParticipantPagesWithTheSameName(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	year := bibTestYear(t, db, "same-name-pages")
	upload := make([]types.Participant, 0)
	for i := 0; i < 30; i++ {
		id := fmt.Sprint(i)
		upload = append(upload, types.Participant{AlternateId: id, Bib: id, First: "Ann", Last: "Same", Birthdate: "1/1/1990", Gender: "F", Distance: "5K"})
	}
	if _, err = db.AddParticipants(year, upload); err != nil {
		t.Fatalf("Error adding participants: %v", err)
	}
	found := make(map[string]bool)
	for page := 0; page < 3; page++ {
		parts, err := db.GetParticipants(year, 10, page, nil)
		if err != nil {
			t.Fatalf("Error getting participants: %v", err)
		}
		for _, part := range parts {
			found[part.AlternateId] = true
		}
	}
	if len(found) != 30 {
		t.Errorf("Found %d people on the pages, expected 30.", len(found))
	}
}

// The latest results are each person's own, whoever else has their bib and whatever other years have.
func TestGetLastResultsWithASharedBib(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupResultTests()
	account, _ := db.AddAccount(accounts[0])
	event, _ := db.AddEvent(types.Event{AccountIdentifier: account.Identifier, Name: "Event 1", Slug: "event1"})
	result := func(person, distance string, occurrence, seconds int) types.Result {
		return types.Result{
			PersonId: person, Bib: "5", First: person, Last: "Runner", Distance: distance, Seconds: seconds,
			Segment: "Finish", Location: "Finish", Occurence: occurrence, Finish: true,
		}
	}
	years := make([]int64, 0)
	for _, year := range []struct {
		name    string
		results []types.Result
	}{
		{"2021", []types.Result{result("one", "5K", 1, 900), result("one", "5K", 2, 1000), result("two", "10K", 1, 2000)}},
		{"2022", []types.Result{result("one", "5K", 1, 5000)}},
	} {
		added, err := db.AddEventYear(types.EventYear{EventIdentifier: event.Identifier, Year: year.name, DateTime: time.Date(2021, 4, 20, 9, 0, 0, 0, time.Local), DaysAllowed: 1, RankingType: "chip"})
		if err != nil {
			t.Fatalf("Error adding event year: %v", err)
		}
		if _, err := db.AddResults(added.Identifier, year.results); err != nil {
			t.Fatalf("Error adding results: %v", err)
		}
		years = append(years, added.Identifier)
	}
	found := func(res []types.Result, err error) []string {
		assert.NoError(t, err)
		output := make([]string, 0)
		for _, r := range res {
			output = append(output, fmt.Sprintf("%v %v", r.PersonId, r.Seconds))
		}
		return output
	}
	assert.Equal(t, []string{"one 1000", "two 2000"}, found(db.GetLastResults(years[0], 0, 0)))
	assert.Equal(t, []string{"two 2000"}, found(db.GetLastResults(years[0], 1, 1)))
	assert.Equal(t, []string{"one 1000"}, found(db.GetDistanceResults(years[0], "5K", 0, 0)))
	assert.Equal(t, []string{"two 2000"}, found(db.GetDistanceResults(years[0], "10K", 10, 0)))
	assert.Equal(t, []string{"one 5000"}, found(db.GetLastResults(years[1], 0, 0)))
}
