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

package handlers

import (
	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v5"
)

// Handler Struct for using methods for handling information.
type Handler struct {
	validate *validator.Validate
}

func (h Handler) Bind(group *echo.Group) {
	// Event Year handlers
	group.POST("/event-year", h.GetEventYear)
	group.POST("/event-year/event", h.GetEventYears)
	group.POST("/event-year/add", h.AddEventYear)
	group.PUT("/event-year/update", h.UpdateEventYear)
	group.DELETE("/event-year/delete", h.DeleteEventYear)
	// Event handlers
	group.POST("/event", h.GetEvent)
	group.GET("/event/all", h.GetEvents)
	group.GET("/event/my", h.GetMyEvents)
	group.POST("/event/add", h.AddEvent)
	group.PUT("/event/update", h.UpdateEvent)
	group.DELETE("/event/delete", h.DeleteEvent)
	// Result handlers
	group.POST("/results", h.GetResults)
	group.POST("/results/all", h.GetAllResults)
	group.POST("/results/multi", h.GetMultiResults)
	group.POST("/results/finish", h.GetFinishResults)
	group.POST("/results/bib", h.GetBibResults)
	group.POST("/results/add", h.AddResults)
	group.GET("/results/stream", h.StreamResults)
	group.DELETE("/results/delete", h.DeleteResults)
	// Participants handlers
	group.POST("/participants", h.GetParticipants)
	group.POST("/participants/add", h.AddParticipants)
	group.DELETE("/participants/delete", h.DeleteParticipants)
	// BibChip handlers
	group.POST("/bibchips", h.GetBibChips)
	group.POST("/bibchips/add", h.AddBibChips)
	group.DELETE("/bibchips/delete", h.DeleteBibChips)
	// Account Login
	limiter := loginRateLimiter()
	group.POST("/account/login", h.Login, limiter)
	group.POST("/account/refresh", h.Refresh, limiter)
	// Blocked/banned emails/phone numbers
	blockedLimiter := rateLimiter("Too Many Requests")
	group.POST("/blocked/phones/add", h.AddBannedPhone, blockedLimiter)
	group.GET("/blocked/phones/get", h.GetBannedPhones)
	group.POST("/blocked/emails/add", h.AddBannedEmail, blockedLimiter)
	group.GET("/blocked/emails/get", h.GetBannedEmails)
	group.POST("/blocked/emails/unblock", h.RemoveBannedEmail, blockedLimiter)
	// SMS Subscriptions
	group.POST("/sms", h.GetSmsSubscriptions)
	group.POST("/sms/add", h.AddSmsSubscription)
	group.POST("/sms/remove", h.RemoveSmsSubscription)
	group.POST("/twilio", h.Twilio)
	// Segments
	group.POST("/segments", h.GetSegments)
	group.POST("/segments/add", h.AddSegments)
	group.DELETE("/segments/delete", h.DeleteSegments)
	// Distances
	group.POST("/distances", h.GetDistances)
	group.POST("/distances/add", h.AddDistances)
	group.DELETE("/distances/delete", h.DeleteDistances)
}

func (h Handler) BindRestricted(group *echo.Group) {
	// Account handlers
	group.POST("/account", h.GetAccount)
	group.GET("/account/all", h.GetAccounts)
	group.POST("/account/logout", h.Logout)
	group.POST("/account/add", h.AddAccount)
	group.PUT("/account/update", h.UpdateAccount)
	group.PUT("/account/password", h.ChangePassword)
	group.PUT("/account/email", h.ChangeEmail)
	group.POST("/account/unlock", h.Unlock)
	group.DELETE("/account/delete", h.DeleteAccount)
	group.PUT("/account/link", h.LinkAccounts)
	group.PUT("/account/unlink", h.UnlinkAccounts)
	// Key handlers
	group.POST("/key", h.GetKeys)
	group.POST("/key/add", h.AddKey)
	group.PUT("/key/update", h.UpdateKey)
	group.DELETE("/key/delete", h.DeleteKey)
	// Event handlers (restricted for website use)
	group.POST("/r/event", h.RGetEvents)
	group.POST("/r/event/add", h.RAddEvent)
	group.PUT("/r/event/update", h.RUpdateEvent)
	group.DELETE("/r/event/delete", h.RDeleteEvent)
	// Event Year handlers (restricted for website use)
	group.POST("/r/event-year", h.RGetEventYears)
	group.POST("/r/event-year/all", h.RGetAllEventYears)
	group.POST("/r/event-year/add", h.RAddEventYear)
	group.PUT("/r/event-year/update", h.RUpdateEventYear)
	group.DELETE("/r/event-year/delete", h.RDeleteEventYear)
	// Participants handlers
	group.POST("/r/participants", h.RGetParticipants)
	group.POST("/r/participants/add", h.RAddParticipant)
	group.POST("/r/participants/add-many", h.RAddManyParticipants)
	group.DELETE("/r/participants/delete", h.RDeleteParticipants)
	group.POST("/r/participants/update", h.RUpdateParticipant)
	group.POST("/r/participants/update-many", h.RUpdateManyParticipants)
	// Unblock phone should be restricted to admins only
	group.POST("/blocked/phones/unblock", h.RemoveBannedPhone)
}

