ESEP Grade Calculator

This library calculates a student’s final numeric and letter grade from three categories:
- Assignments (50%)
- Exams (35%)
- Essays (15%)

Weighted average formula:
final = avg(assignments)*0.50 + avg(exams)*0.35 + avg(essays)*0.15

Letter scale:
A = 90 and above
B = 80 to 89.99
C = 70 to 79.99
D = 60 to 69.99
F = below 60

Passing is C or higher.

Requirements:
- Go 1.24+ installed

Project Layout:
grade-calculator/grade_calculator.go
grade-calculator/grade_calculator_test.go
README.MD
go.mod

Run Unit Tests:
cd grade-calculator
go test ./...

Run with Coverage:
cd grade-calculator
go test -cover ./...
go test -coverprofile=coverage.txt ./...
go tool cover -func=coverage.txt

Notes:
- Empty categories are treated as 0 average.
- Weights default to 50/35/15 but can be customized in code.
