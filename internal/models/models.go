package models

import "time"

// Activity representa una actividad en NeoLMS
type Activity struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Type        string    `json:"type"` // assignment, quiz, discussion, page
	CourseID    int       `json:"course_id"`
	DueDate     string    `json:"due_date,omitempty"`
	MaxScore    int       `json:"max_score,omitempty"`
	Published   bool      `json:"published"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Grades      []Grade   `json:"grades,omitempty"`
}

// Grade representa una calificación de una actividad
type Grade struct {
	StudentID   int       `json:"student_id"`
	StudentName string    `json:"student_name"`
	Score       float64   `json:"score"`
	MaxScore    int       `json:"max_score"`
	Percentage  float64   `json:"percentage"`
	SubmittedAt time.Time `json:"submitted_at,omitempty"`
	GradedAt    time.Time `json:"graded_at,omitempty"`
	Comments    string    `json:"comments,omitempty"`
}

// Course representa un curso en NeoLMS
type Course struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	Description string    `json:"description,omitempty"`
	Status      string    `json:"status"` // active, completed, archived
	StartDate   string    `json:"start_date,omitempty"`
	EndDate     string    `json:"end_date,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// Student representa un estudiante en NeoLMS
type Student struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	StudentID string `json:"student_id,omitempty"` // matrícula
}

// Submission representa una entrega de actividad
type Submission struct {
	ID           int       `json:"id"`
	ActivityID   int       `json:"activity_id"`
	StudentID    int       `json:"student_id"`
	SubmittedAt  time.Time `json:"submitted_at"`
	Attachments  []string  `json:"attachments,omitempty"`
	TextContent  string    `json:"text_content,omitempty"`
	Grade        *Grade    `json:"grade,omitempty"`
}
