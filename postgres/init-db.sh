#!/bin/sh
# Runs once, on the first start of an empty postgres_data volume.
# Creates the test database next to the main one (POSTGRES_DB).
set -e

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<SQL
CREATE DATABASE "$POSTGRES_DB_TEST";
SQL
