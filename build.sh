#!/usr/bin/env bash

cd "$(dirname "$0")"

echo "info: building dns-resolver..."

go mod tidy

go build -o dns main.go dns_parser.go slice_reader.go

BUILD_RESULT=$?

if [ $BUILD_RESULT -eq 0 ]; then
    echo "info: build succeeded"
else
    echo "error: build failed with exit code $BUILD_RESULT"
    exit $BUILD_RESULT
fi
