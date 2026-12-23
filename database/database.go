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

package database

import (
	"chronokeep/results/types"
	"chronokeep/results/util"
	"time"
)

const (
	MaxOpenConnections    = 20
	MaxIdleConnections    = 20
	MaxConnectionLifetime = time.Minute * 5
	CurrentVersion        = 27
	// UpdateTimeout is how long updating to a new version can take. An update can change every result there is.
	UpdateTimeout = time.Minute * 30
)


type Database interface {
	// Database Base Functions
	Setup(config *util.Config) error
	SetSetting(name, value string) error
	// Account Functions
	GetAccount(email string) (*types.Account, error)
	GetAccountByKey(key string) (*types.Account, error)
	GetAccountByID(id int64) (*types.Account, error)
	GetAccountByAuthID(id int64) (*types.Account, error)
	GetAccounts() ([]types.Account, error)
	GetLinkedAccounts(account int64) ([]types.Account, error)
	GetAllLinks() ([]types.AccountLink, error)
	LinkAccounts(main types.Account, sub types.Account) error
	UnlinkAccounts(main types.Account, sub types.Account) error
	AddAccount(account types.Account) (*types.Account, error)
	DeleteAccount(id int64) error
	ResurrectAccount(email string) error
	// ReleaseEmail gives every account but keep, deleted or not, that has the email (in any case)
	// one nobody can have instead.
	ReleaseEmail(email string, keep int64) error
	GetDeletedAccount(email string) (*types.Account, error)
	UpdateAccount(account types.Account) error
	// Call Record Functions
	GetAccountCallRecords(account int64) ([]types.CallRecord, error)
	GetCallRecord(account int64, inTime int64) (*types.CallRecord, error)
	AddCallRecord(record types.CallRecord) error
	AddCallRecords(records []types.CallRecord) error
	// EventYear Functions
	GetAllEventYears() ([]types.EventYear, error)
	GetEventYear(event_slug, year string) (*types.EventYear, error)
	GetEventYears(event_slug string) ([]types.EventYear, error)
	AddEventYear(year types.EventYear) (*types.EventYear, error)
	DeleteEventYear(year types.EventYear) error
	UpdateEventYear(year types.EventYear) error
	// Event Functions
	GetEvent(slug string) (*types.Event, error)
	GetEvents() ([]types.Event, error)
	GetAllEvents() ([]types.Event, error)
	GetAccountEvents(account int64) ([]types.Event, error)
	AddEvent(event types.Event) (*types.Event, error)
	DeleteEvent(event types.Event) error
	UpdateEvent(event types.Event) error
	// Key Functions
	GetAccountKeys(account int64) ([]types.Key, error)
	GetKey(key string) (*types.Key, error)
	AddKey(key types.Key) (*types.Key, error)
	DeleteKey(key types.Key) error
	UpdateKey(key types.Key) error
	// Result Functions
	GetResults(eventYearID int64, limit, page int) ([]types.Result, error)
	GetLastResults(eventYearID int64, limit, page int) ([]types.Result, error)
	GetDistanceResults(eventYearID int64, distance string, limit, page int) ([]types.Result, error)
	GetAllDistanceResults(eventYearID int64, distance string, limit, page int) ([]types.Result, error)
	GetFinishResults(eventYearID int64, distance string, limit, page int) ([]types.Result, error)
	GetBibResults(eventYearID int64, bib string) ([]types.Result, error)
	DeleteResults(eventYearID int64, results []types.Result) (int64, error)
	DeleteDistanceResults(eventYearId int64, distance string) (int64, error)
	DeleteEventResults(eventYearID int64) (int64, error)
	AddResults(eventYearID int64, results []types.Result) ([]types.Result, error)
	// Multi-Get Functions
	GetAccountAndEvent(slug string) (*types.MultiGet, error)
	GetAccountEventAndYear(slug, year string) (*types.MultiGet, error)
	GetEventAndYear(slug string, year string) (*types.MultiGet, error)
	GetKeyAndAccount(key string) (*types.MultiKey, error)
	// Person Functions
	GetPerson(slug, year, bib string) (*types.Person, error)
	GetPeople(slug, year string) ([]types.Person, error)
	AddPerson(eventYearID int64, person types.Person) (*types.Person, error)
	AddPeople(eventYearID int64, people []types.Person) ([]types.Person, error)
	DeletePeople(eventYearID int64, alternateIds []string) (int64, error)
	UpdatePerson(eventYearID int64, person types.Person) (*types.Person, error)
	// Registration Functions
	AddParticipants(eventYearID int64, participant []types.Participant) ([]types.Participant, error)
	GetParticipants(eventYearID int64, limit, page int, updatedAfter *int64) ([]types.Participant, error)
	DeleteParticipants(eventYearID int64, alternateIds []string) (int64, error)
	UpdateParticipant(eventYearID int64, participant types.Participant) (*types.Participant, error)
	UpdateParticipants(eventYearID int64, participant []types.Participant) ([]types.Participant, error)
	// BibChip Functions
	GetBibChips(eventYearID int64) ([]types.BibChip, error)
	AddBibChips(eventYearID int64, bibChips []types.BibChip) ([]types.BibChip, error)
	DeleteBibChips(eventYearID int64) (int64, error)
	// Email and Phone blocking functions
	AddBlockedPhone(phone string) error
	AddBlockedPhones(phones []string) error
	GetBlockedPhones() ([]string, error)
	UnblockPhone(phone string) error
	// AddBlockedEmail adds an email to the blocked list, and says whether it wasn't there already.
	AddBlockedEmail(email string) (bool, error)
	AddBlockedEmails(emails []string) error
	GetBlockedEmails() ([]string, error)
	UnblockEmail(email string) error
	// Text subscription functions
	AddSubscribedPhone(eventYearID int64, subscription types.SmsSubscription) error
	RemoveSubscribedPhone(eventYearID int64, phone string) error
	GetSubscribedPhones(eventYearID int64) ([]types.SmsSubscription, error)
	// Segment functions
	AddSegments(eventYearID int64, segments []types.Segment) ([]types.Segment, error)
	GetDistanceSegments(eventYearID int64, distance string) ([]types.Segment, error)
	GetSegments(eventYearID int64) ([]types.Segment, error)
	DeleteSegments(eventYearID int64) (int64, error)
	// Distance functions
	AddDistances(eventYearID int64, distances []types.Distance) ([]types.Distance, error)
	GetDistance(eventYearID int64, distance_name string) (*types.Distance, error)
	GetDistances(eventYearID int64) ([]types.Distance, error)
	DeleteDistances(eventYearID int64) (int64, error)
	// Course functions
	// ReplaceCourses saves an event year's distances, segments, and courses in place of all the ones it has.
	ReplaceCourses(eventYearID int64, distances []types.Distance, segments []types.Segment, courses []types.Course) error
	// GetCourse gives the course of one distance, or nil if it doesn't have one.
	GetCourse(eventYearID int64, distance string) (*types.Course, error)
	GetCourses(eventYearID int64) ([]types.Course, error)
	// DeleteCourses removes an event year's distances, segments, and courses.
	DeleteCourses(eventYearID int64) (int64, error)
	// Close the database.
	Close()
}

