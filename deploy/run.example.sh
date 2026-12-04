#!/bin/bash
# An example of the run.sh that chronokeep-results.service starts. Copy it to /chronokeep/results/run.sh
# and fill in the values, which are secrets: the real run.sh is never committed.

export DB_CONNECTOR="postgres"
export DB_NAME="chronokeep_results"
export DB_HOST="localhost"
export DB_PORT=25060
export DB_USER="chronokeep_results"
export DB_PASSWORD="<database password>"
export PORT=8111
export VERSION="production"
export AUTOTLS="disabled"
export DOMAIN="api.chronokeep.com"
# signs the tokens for taking an email off the blocked list, at least 20 characters
export SECRET_KEY="<random string>"
# the accounts API's internal address and its INTERNAL_KEY
export ACCOUNTS_URL="http://127.0.0.1:8114"
export INTERNAL_KEY="<the accounts API's INTERNAL_KEY>"
# only for SMS alerts
export TWILIO_AUTH_TOKEN=""
export TWILIO_RESPONSE_WEBHOOK_URL=""
export BAN_ALLOWLIST=""

DIR=/chronokeep/results
now=`date +"%Y-%m-%d"`
${DIR}/results &>> ${DIR}/logs/${now}-output.log
