@echo off
echo Running backend tests...
go test -v ./...
if %errorlevel% neq 0 (
    echo Backend tests failed!
    exit /b 1
)
echo Backend tests passed!

echo Running frontend tests...
npm test
if %errorlevel% neq 0 (
    echo Frontend tests failed!
    exit /b 1
)
echo Frontend tests passed!

echo All tests passed!