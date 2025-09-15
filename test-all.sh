#!/bin/bash

# Script to run all tests for CodeStash project

echo "Running backend tests..."
go test -v ./...

if [ $? -ne 0 ]; then
    echo "Backend tests failed!"
    exit 1
fi

echo "Backend tests passed!"

echo "Running frontend tests..."
npm test

if [ $? -ne 0 ]; then
    echo "Frontend tests failed!"
    exit 1
fi

echo "Frontend tests passed!"

echo "All tests passed!"