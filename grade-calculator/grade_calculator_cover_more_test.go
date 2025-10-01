package esepunittests

import "testing"

func TestGradeTypeStringAndEmptyAverages(t *testing.T) {
	// Cover GradeType.String()
	if Assignment.String() != "assignment" {
		t.Fatalf("Assignment.String mismatch")
	}
	if Exam.String() != "exam" {
		t.Fatalf("Exam.String mismatch")
	}
	if Essay.String() != "essay" {
		t.Fatalf("Essay.String mismatch")
	}

	// Cover empty-slice average path and final grade from all empty
	gc := NewGradeCalculator()
	if gc.GetFinalGrade() != "F" {
		t.Fatalf("Empty categories should yield F")
	}
	_ = gc.calculateNumericalGrade()
}
