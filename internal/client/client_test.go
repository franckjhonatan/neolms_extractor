package client

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNew(t *testing.T) {
	c := New("https://neolms.example.com", "test-token")

	if c.BaseURL != "https://neolms.example.com" {
		t.Errorf("Expected BaseURL to be https://neolms.example.com, got %s", c.BaseURL)
	}

	if c.Token != "test-token" {
		t.Errorf("Expected Token to be test-token, got %s", c.Token)
	}

	if c.HTTPClient == nil {
		t.Error("Expected HTTPClient to be initialized")
	}
}

func TestGetCourses(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/courses" {
			t.Errorf("Expected path /api/v1/courses, got %s", r.URL.Path)
		}

		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("Expected Authorization header Bearer test-token, got %s", r.Header.Get("Authorization"))
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[{"id": 1, "name": "Test Course", "code": "TC101", "status": "active"}]`))
	}))
	defer server.Close()

	c := New(server.URL, "test-token")
	courses, err := c.GetCourses(false)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(courses) != 1 {
		t.Fatalf("Expected 1 course, got %d", len(courses))
	}

	if courses[0].Name != "Test Course" {
		t.Errorf("Expected course name 'Test Course', got '%s'", courses[0].Name)
	}
}

func TestGetActivities(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		switch r.URL.Path {
		case "/api/v1/courses/1/assignments":
			w.Write([]byte(`[{"id": 1, "name": "Assignment 1", "points_possible": 100}]`))
		case "/api/v1/courses/1/quizzes":
			w.Write([]byte(`[{"id": 2, "title": "Quiz 1", "points_possible": 50}]`))
		case "/api/v1/courses/1/discussion_topics":
			w.Write([]byte(`[{"id": 3, "title": "Discussion 1"}]`))
		default:
			w.Write([]byte(`[]`))
		}
	}))
	defer server.Close()

	c := New(server.URL, "test-token")
	activities, err := c.GetActivities(1, "")

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(activities) != 3 {
		t.Fatalf("Expected 3 activities, got %d", len(activities))
	}
}

func TestDoRequestError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error": "invalid token"}`))
	}))
	defer server.Close()

	c := New(server.URL, "invalid-token")
	_, err := c.GetCourses(false)

	if err == nil {
		t.Error("Expected error for unauthorized request")
	}
}
