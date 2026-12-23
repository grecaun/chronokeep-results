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
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func setupCourseYears(t *testing.T, db *Postgres) (int64, int64) {
	account, err := db.AddAccount(types.Account{Name: "John Smith", Email: "courses@test.com", Type: "admin"})
	if err != nil {
		t.Fatalf("Error adding account: %v", err)
	}
	event, err := db.AddEvent(types.Event{AccountIdentifier: account.Identifier, Name: "Event 1", Slug: "event1"})
	if err != nil {
		t.Fatalf("Error adding event: %v", err)
	}
	years := make([]int64, 0)
	for _, year := range []string{"2021", "2022"} {
		added, err := db.AddEventYear(types.EventYear{
			EventIdentifier: event.Identifier,
			Year:            year,
			DateTime:        time.Date(2021, 04, 20, 9, 0, 0, 0, time.Local),
			DaysAllowed:     1,
			RankingType:     "chip",
		})
		if err != nil {
			t.Fatalf("Error adding event year: %v", err)
		}
		years = append(years, added.Identifier)
	}
	return years[0], years[1]
}

// checkCourses checks that an event year has exactly these, whatever order they come in.
func checkCourses(t *testing.T, db *Postgres, year int64, distances []types.Distance, segments []types.Segment, courses []types.Course) {
	t.Helper()
	gotDistances, err := db.GetDistances(year)
	if assert.NoError(t, err) {
		for i := range gotDistances {
			gotDistances[i].Identifier = 0
		}
		assert.ElementsMatch(t, distances, gotDistances)
	}
	gotSegments, err := db.GetSegments(year)
	if assert.NoError(t, err) {
		for i := range gotSegments {
			gotSegments[i].Identifier = 0
		}
		assert.ElementsMatch(t, segments, gotSegments)
	}
	gotCourses, err := db.GetCourses(year)
	if assert.NoError(t, err) {
		for i := range gotCourses {
			gotCourses[i].Identifier = 0
		}
		assert.ElementsMatch(t, courses, gotCourses)
	}
}

var (
	courseDistances = []types.Distance{
		{Name: "Marathon", Certification: "WA555221", DistanceValue: 26.21875, DistanceUnit: "mi"},
		{Name: "Fun Run", DistanceValue: 1.5, DistanceUnit: "km"},
	}
	courseSegments = []types.Segment{
		{Location: "Aid 1", DistanceName: "Marathon", Name: "Aid 1", DistanceValue: 7.25, DistanceUnit: "mi", GPS: "47.1,-122.5"},
		{Location: "Finish", DistanceName: "Marathon", Name: "Finish", DistanceValue: 26.2, DistanceUnit: "mi"},
	}
	courseCourses = []types.Course{
		// as big as a long course that was recorded every second
		{DistanceName: "Marathon", GPX: "<gpx>Piñon & Ümlaut" + strings.Repeat("<trkpt lat=\"47.123456\" lon=\"-122.123456\"/>", 20000) + "</gpx>"},
	}
)

func TestReplaceCourses(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("Error setting up tests. %v", err)
	}
	defer finalize(t)
	year, other := setupCourseYears(t, db)
	checkCourses(t, db, year, []types.Distance{}, []types.Segment{}, []types.Course{})
	// Ones sent the old way are replaced too.
	_, err = db.AddDistances(year, []types.Distance{{Name: "Old Name", Certification: "OLD"}})
	assert.NoError(t, err)
	_, err = db.AddSegments(year, []types.Segment{{Location: "Old", DistanceName: "Old Name", Name: "Old", DistanceValue: 1, DistanceUnit: "mi"}})
	assert.NoError(t, err)
	assert.NoError(t, db.ReplaceCourses(year, courseDistances, courseSegments, courseCourses))
	assert.NoError(t, db.ReplaceCourses(other, courseDistances, courseSegments, courseCourses))
	checkCourses(t, db, year, courseDistances, courseSegments, courseCourses)
	// One distance's course can be found by itself.
	course, err := db.GetCourse(year, courseCourses[0].DistanceName)
	if assert.NoError(t, err) && assert.NotNil(t, course) {
		assert.True(t, courseCourses[0].Equals(*course))
	}
	course, err = db.GetCourse(year, "Not A Distance")
	assert.NoError(t, err)
	assert.Nil(t, course)
	// The same ones can be sent again.
	assert.NoError(t, db.ReplaceCourses(year, courseDistances, courseSegments, courseCourses))
	checkCourses(t, db, year, courseDistances, courseSegments, courseCourses)
	// A renamed distance and one that lost its course don't leave the old ones behind.
	renamed := []types.Distance{{Name: "Full Marathon", DistanceValue: 42.195, DistanceUnit: "km"}}
	assert.NoError(t, db.ReplaceCourses(year, renamed, nil, nil))
	checkCourses(t, db, year, renamed, []types.Segment{}, []types.Course{})
	checkCourses(t, db, other, courseDistances, courseSegments, courseCourses)
	// An old desktop app updating the certification doesn't lose the length.
	_, err = db.AddDistances(year, []types.Distance{{Name: "Full Marathon", Certification: "WA1"}})
	assert.NoError(t, err)
	dist, err := db.GetDistance(year, "Full Marathon")
	if assert.NoError(t, err) && assert.NotNil(t, dist) {
		assert.Equal(t, "WA1", dist.Certification)
		assert.Equal(t, 42.195, dist.DistanceValue)
		assert.Equal(t, "km", dist.DistanceUnit)
	}
}

// If one of them can't be saved, what was there stays.
func TestReplaceCoursesFailure(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("Error setting up tests. %v", err)
	}
	defer finalize(t)
	year, _ := setupCourseYears(t, db)
	assert.NoError(t, db.ReplaceCourses(year, courseDistances, courseSegments, courseCourses))
	// Make adding a course fail after everything else has been replaced.
	_, err = db.db.Exec(context.Background(), "ALTER TABLE courses RENAME COLUMN gpx TO gpx_gone;")
	assert.NoError(t, err)
	assert.Error(t, db.ReplaceCourses(year, []types.Distance{{Name: "New"}}, nil, courseCourses))
	_, err = db.db.Exec(context.Background(), "ALTER TABLE courses RENAME COLUMN gpx_gone TO gpx;")
	assert.NoError(t, err)
	checkCourses(t, db, year, courseDistances, courseSegments, courseCourses)
}

func TestDeleteCourses(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("Error setting up tests. %v", err)
	}
	defer finalize(t)
	year, other := setupCourseYears(t, db)
	count, err := db.DeleteCourses(year)
	assert.NoError(t, err)
	assert.Equal(t, int64(0), count)
	assert.NoError(t, db.ReplaceCourses(year, courseDistances, courseSegments, courseCourses))
	assert.NoError(t, db.ReplaceCourses(other, courseDistances, courseSegments, courseCourses))
	count, err = db.DeleteCourses(year)
	assert.NoError(t, err)
	assert.Equal(t, int64(5), count)
	checkCourses(t, db, year, []types.Distance{}, []types.Segment{}, []types.Course{})
	checkCourses(t, db, other, courseDistances, courseSegments, courseCourses)
}

// Version 27 adds the length of a distance and the courses, and keeps the distances that were there.
func TestUpgradeAddsCourses(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("Error setting up tests. %v", err)
	}
	defer finalize(t)
	year, _ := setupCourseYears(t, db)
	old := []types.Distance{{Name: "Marathon", Certification: "WA555221"}}
	_, err = db.AddDistances(year, old)
	assert.NoError(t, err)
	// Put the database back to how version 26 had it.
	for _, query := range []string{
		"DROP TABLE courses;",
		"ALTER TABLE distances DROP COLUMN distance_value;",
		"ALTER TABLE distances DROP COLUMN distance_unit;",
	} {
		_, err = db.db.Exec(context.Background(), query)
		if err != nil {
			t.Fatalf("Error running %s: %v", query, err)
		}
	}
	db.SetSetting("version", "26")
	err = db.updateTables(26, 27)
	if err != nil {
		t.Fatalf("Error updating to version 27: %v", err)
	}
	assert.Equal(t, 27, db.checkVersion())
	checkCourses(t, db, year, old, []types.Segment{}, []types.Course{})
	assert.NoError(t, db.ReplaceCourses(year, courseDistances, courseSegments, courseCourses))
	checkCourses(t, db, year, courseDistances, courseSegments, courseCourses)
}
