#!/bin/sh

HOST=127.0.0.1 \
    PORT=3000 \
    LOG_LEVEL=info \
    JWT_SECRET=mti123 \
    JWT_EXPIRY_HOURS=24 go run cmd/app/main.go