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
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

const (
	// loginRate is how many requests an IP address can make each second to a rate limited route once
	// its burst is used up: one every six seconds, so ten a minute.
	loginRate = 1.0 / 6.0
	// loginBurst is how many requests an IP address can make at once before it's slowed down.
	loginBurst = 10
)

// rateLimiter limits how often each IP address can use the routes it's added to, to loginBurst at once
// and then loginRate each second. Each call has its own count. The IP comes from ClientIP, so
// clients behind nginx are counted apart but nobody else can fake theirs with X-Forwarded-For.
func rateLimiter(message string) echo.MiddlewareFunc {
	return middleware.RateLimiterWithConfig(middleware.RateLimiterConfig{
		Store: middleware.NewRateLimiterMemoryStoreWithConfig(middleware.RateLimiterMemoryStoreConfig{
			Rate:      loginRate,
			Burst:     loginBurst,
			ExpiresIn: 10 * time.Minute,
		}),
		DenyHandler: func(c *echo.Context, identifier string, err error) error {
			return getAPIError(c, http.StatusTooManyRequests, message, err)
		},
	})
}
