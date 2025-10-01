package esepunittests

type GradeCalculator struct {
	assignments []Grade
	exams       []Grade
	essays      []Grade
}

type GradeType int

const (
	Assignment GradeType = iota
	Exam
	Essay
)

var gradeTypeName = map[GradeType]string{
	Assignment: "assignment",
	Exam:       "exam",
	Essay:      "essay",
}

func (gt GradeType) String() string { return gradeTypeName[gt] }

type Grade struct {
	Name  string
	Grade float64 // use float to avoid truncation
	Type  GradeType
}

func NewGradeCalculator() *GradeCalculator {
	return &GradeCalculator{
		assignments: make([]Grade, 0),
		exams:       make([]Grade, 0),
		essays:      make([]Grade, 0),
	}
}

func (gc *GradeCalculator) GetFinalGrade() string {
	n := gc.calculateNumericalGrade()

	if n >= 90 {
		return "A"
	} else if n >= 80 {
		return "B"
	} else if n >= 70 {
		return "C"
	} else if n >= 60 {
		return "D"
	}
	return "F"
}

func (gc *GradeCalculator) AddGrade(name string, grade int, gradeType GradeType) {
	g := Grade{Name: name, Grade: float64(grade), Type: gradeType}

	switch gradeType {
	case Assignment:
		gc.assignments = append(gc.assignments, g)
	case Exam:
		gc.exams = append(gc.exams, g)
	case Essay:
		gc.essays = append(gc.essays, g)
	}
}

func (gc *GradeCalculator) calculateNumericalGrade() float64 {
	assignmentAvg := computeAverage(gc.assignments) // assignments 50%
	examAvg := computeAverage(gc.exams)             // exams 35%
	essayAvg := computeAverage(gc.essays)           // essays 15%

	weighted := assignmentAvg*0.50 + examAvg*0.35 + essayAvg*0.15
	return weighted
}

func computeAverage(grades []Grade) float64 {
	if len(grades) == 0 {
		return 0
	}
	sum := 0.0
	for i := range grades {
		sum += grades[i].Grade
	}
	return sum / float64(len(grades))
}
