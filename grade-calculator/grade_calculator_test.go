package esepunittests

import "testing"

func TestGetGradeA(t *testing.T) {
	expected := "A"
	gc := NewGradeCalculator()

	gc.AddGrade("open source assignment", 100, Assignment)
	gc.AddGrade("exam 1", 100, Exam)
	gc.AddGrade("essay on ai ethics", 100, Essay)

	if got := gc.GetFinalGrade(); got != expected {
		t.Errorf("Expected %q, got %q", expected, got)
	}
}

func TestGetGradeB(t *testing.T) {
	expected := "B"
	gc := NewGradeCalculator()

	gc.AddGrade("open source assignment", 80, Assignment)
	gc.AddGrade("exam 1", 81, Exam)
	gc.AddGrade("essay on ai ethics", 85, Essay)

	if got := gc.GetFinalGrade(); got != expected {
		t.Errorf("Expected %q, got %q", expected, got)
	}
}

// Fix: this test was incorrect because high 90s cannot yield an F.
// Provide inputs that truly produce an F.
func TestGetGradeF(t *testing.T) {
	expected := "F"
	gc := NewGradeCalculator()

	gc.AddGrade("open source assignment", 20, Assignment) // drag down assignments
	gc.AddGrade("exam 1", 50, Exam)
	gc.AddGrade("essay on ai ethics", 40, Essay)

	if got := gc.GetFinalGrade(); got != expected {
		t.Errorf("Expected %q, got %q", expected, got)
	}
}

// Extra coverage: boundaries and empty categories

func TestBoundaries(t *testing.T) {
	// Exactly on boundaries should map to the higher letter
	gc := NewGradeCalculator()
	gc.AddGrade("assignment", 90, Assignment)
	// exams, essays empty (treated as 0)
	if gc.GetFinalGrade() != "A" {
		t.Errorf("90 should be A threshold")
	}

	gc = NewGradeCalculator()
	gc.AddGrade("assignment", 80, Assignment)
	if gc.GetFinalGrade() != "B" {
		t.Errorf("80 should be B threshold")
	}

	gc = NewGradeCalculator()
	gc.AddGrade("assignment", 70, Assignment)
	if gc.GetFinalGrade() != "C" {
		t.Errorf("70 should be C threshold")
	}

	gc = NewGradeCalculator()
	gc.AddGrade("assignment", 60, Assignment)
	if gc.GetFinalGrade() != "D" {
		t.Errorf("60 should be D threshold")
	}
}

func TestEmptyCategoriesAreZero(t *testing.T) {
	gc := NewGradeCalculator()
	// No grades at all
	if gc.GetFinalGrade() != "F" {
		t.Errorf("Empty categories should yield F")
	}
}
