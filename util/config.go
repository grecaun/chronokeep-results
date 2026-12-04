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

package util

import (
	"os"
	"strconv"
	"strings"

	log "github.com/sirupsen/logrus"

	"github.com/joho/godotenv"
	"github.com/pkg/errors"
)

// GetConfig returns a config struct filled with values stored in local environment variables
func GetConfig() (*Config, error) {
	err := godotenv.Load()
	if err != nil {
		log.Info(".env file wasn't loaded.")
	}
	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		return nil, errors.New("DB_NAME not found in environment")
	}

	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		return nil, errors.New("DB_HOST not found in environment")
	}

	dbPort, err := strconv.Atoi(os.Getenv("DB_PORT"))
	if err != nil || dbPort < 0 {
		return nil, errors.New("DB_PORT not found in environment")
	}

	dbUser := os.Getenv("DB_USER")
	if dbUser == "" {
		return nil, errors.New("DB_USER not found in environment")
	}

	dbPassword := os.Getenv("DB_PASSWORD")

	dbDriver := os.Getenv("DB_CONNECTOR")
	if dbDriver == "" {
		dbDriver = "mysql"
	}

	recordInterval, err := strconv.Atoi(os.Getenv("RECORD_INTERVAL"))
	if err != nil || recordInterval < 60 {
		recordInterval = 300
	}

	port, err := strconv.Atoi(os.Getenv("PORT"))
	if err != nil || port <= 0 || port > 65535 {
		port = 8181
	}

	development := os.Getenv("VERSION") != "production"

	autotls := os.Getenv("AUTOTLS") == "enabled"

	secret_key := os.Getenv("SECRET_KEY")
	if secret_key == "" || len(secret_key) < 20 {
		return nil, errors.New("SECRET_KEY not set or under 20 characters")
	}

	// The accounts API's internal address, such as http://127.0.0.1:8114, and the key it expects.
	// Access tokens are checked there; logging in happens there too.
	accounts_url := os.Getenv("ACCOUNTS_URL")
	if accounts_url == "" {
		return nil, errors.New("ACCOUNTS_URL not set")
	}

	internal_key := os.Getenv("INTERNAL_KEY")
	if internal_key == "" || len(internal_key) < 20 {
		return nil, errors.New("INTERNAL_KEY not set or under 20 characters")
	}

	twilio_auth_token := os.Getenv("TWILIO_AUTH_TOKEN")
	twilio_response_webhook_url := os.Getenv("TWILIO_RESPONSE_WEBHOOK_URL")

	domain := os.Getenv("DOMAIN")

	// IPs or CIDRs, separated by commas, that are never banned for probing (see handlers.ProbeBanner)
	var banAllowlist []string
	for _, entry := range strings.Split(os.Getenv("BAN_ALLOWLIST"), ",") {
		if entry = strings.TrimSpace(entry); entry != "" {
			banAllowlist = append(banAllowlist, entry)
		}
	}

	return &Config{
		DBName:                   dbName,
		DBHost:                   dbHost,
		DBPort:                   dbPort,
		DBUser:                   dbUser,
		DBPassword:               dbPassword,
		DBDriver:                 dbDriver,
		RecordInterval:           recordInterval,
		Port:                     port,
		Development:              development,
		AutoTLS:                  autotls,
		SecretKey:                secret_key,
		AccountsURL:              accounts_url,
		InternalKey:              internal_key,
		Domain:                   domain,
		TwilioAuthToken:          twilio_auth_token,
		TwilioResponseWebhookURL: twilio_response_webhook_url,
		BanAllowlist:             banAllowlist,
	}, nil
}

// Config is the struct that holds all of the config values for connecting to a database
type Config struct {
	DBName                   string
	DBHost                   string
	DBPort                   int
	DBUser                   string
	DBPassword               string
	DBDriver                 string
	RecordInterval           int
	Port                     int
	Development              bool
	AutoTLS                  bool
	// SecretKey signs the links for undoing an unsubscribe.
	SecretKey                string
	AccountsURL              string
	InternalKey              string
	Domain                   string
	TwilioAuthToken          string
	TwilioResponseWebhookURL string
	BanAllowlist             []string
}

