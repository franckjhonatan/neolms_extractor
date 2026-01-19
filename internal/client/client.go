package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/franckjhonatan/neolms_extractor/internal/models"
)

// Client representa el cliente HTTP para NeoLMS
type Client struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

// New crea una nueva instancia del cliente
func New(baseURL, token string) *Client {
	return &Client{
		BaseURL: baseURL,
		Token:   token,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// doRequest realiza una petición HTTP autenticada
func (c *Client) doRequest(method, endpoint string, params url.Values) ([]byte, error) {
	reqURL := fmt.Sprintf("%s%s", c.BaseURL, endpoint)
	if params != nil {
		reqURL = fmt.Sprintf("%s?%s", reqURL, params.Encode())
	}

	req, err := http.NewRequest(method, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("error creando request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.Token))
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error en request HTTP: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error leyendo respuesta: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("error HTTP %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}

// GetCourses obtiene la lista de cursos
func (c *Client) GetCourses(activeOnly bool) ([]models.Course, error) {
	params := url.Values{}
	if activeOnly {
		params.Set("enrollment_state", "active")
	}

	body, err := c.doRequest("GET", "/api/v1/courses", params)
	if err != nil {
		return nil, err
	}

	var courses []models.Course
	if err := json.Unmarshal(body, &courses); err != nil {
		return nil, fmt.Errorf("error parseando JSON: %w", err)
	}

	return courses, nil
}

// GetActivities obtiene las actividades de un curso
func (c *Client) GetActivities(courseID int, activityType string) ([]models.Activity, error) {
	var activities []models.Activity

	// Obtener assignments
	if activityType == "" || activityType == "assignment" {
		assignments, err := c.getAssignments(courseID)
		if err != nil {
			return nil, err
		}
		activities = append(activities, assignments...)
	}

	// Obtener quizzes
	if activityType == "" || activityType == "quiz" {
		quizzes, err := c.getQuizzes(courseID)
		if err != nil {
			return nil, err
		}
		activities = append(activities, quizzes...)
	}

	// Obtener discussions
	if activityType == "" || activityType == "discussion" {
		discussions, err := c.getDiscussions(courseID)
		if err != nil {
			return nil, err
		}
		activities = append(activities, discussions...)
	}

	return activities, nil
}

func (c *Client) getAssignments(courseID int) ([]models.Activity, error) {
	endpoint := fmt.Sprintf("/api/v1/courses/%d/assignments", courseID)
	body, err := c.doRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var rawAssignments []struct {
		ID          int    `json:"id"`
		Name        string `json:"name"`
		Description string `json:"description"`
		DueAt       string `json:"due_at"`
		PointsPossible float64 `json:"points_possible"`
		Published   bool   `json:"published"`
	}

	if err := json.Unmarshal(body, &rawAssignments); err != nil {
		return nil, fmt.Errorf("error parseando assignments: %w", err)
	}

	activities := make([]models.Activity, len(rawAssignments))
	for i, a := range rawAssignments {
		activities[i] = models.Activity{
			ID:          a.ID,
			Name:        a.Name,
			Description: a.Description,
			Type:        "assignment",
			CourseID:    courseID,
			DueDate:     a.DueAt,
			MaxScore:    int(a.PointsPossible),
			Published:   a.Published,
		}
	}

	return activities, nil
}

func (c *Client) getQuizzes(courseID int) ([]models.Activity, error) {
	endpoint := fmt.Sprintf("/api/v1/courses/%d/quizzes", courseID)
	body, err := c.doRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var rawQuizzes []struct {
		ID          int    `json:"id"`
		Title       string `json:"title"`
		Description string `json:"description"`
		DueAt       string `json:"due_at"`
		PointsPossible float64 `json:"points_possible"`
		Published   bool   `json:"published"`
	}

	if err := json.Unmarshal(body, &rawQuizzes); err != nil {
		return nil, fmt.Errorf("error parseando quizzes: %w", err)
	}

	activities := make([]models.Activity, len(rawQuizzes))
	for i, q := range rawQuizzes {
		activities[i] = models.Activity{
			ID:          q.ID,
			Name:        q.Title,
			Description: q.Description,
			Type:        "quiz",
			CourseID:    courseID,
			DueDate:     q.DueAt,
			MaxScore:    int(q.PointsPossible),
			Published:   q.Published,
		}
	}

	return activities, nil
}

func (c *Client) getDiscussions(courseID int) ([]models.Activity, error) {
	endpoint := fmt.Sprintf("/api/v1/courses/%d/discussion_topics", courseID)
	body, err := c.doRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var rawDiscussions []struct {
		ID          int    `json:"id"`
		Title       string `json:"title"`
		Message     string `json:"message"`
		Published   bool   `json:"published"`
	}

	if err := json.Unmarshal(body, &rawDiscussions); err != nil {
		return nil, fmt.Errorf("error parseando discussions: %w", err)
	}

	activities := make([]models.Activity, len(rawDiscussions))
	for i, d := range rawDiscussions {
		activities[i] = models.Activity{
			ID:          d.ID,
			Name:        d.Title,
			Description: d.Message,
			Type:        "discussion",
			CourseID:    courseID,
			Published:   d.Published,
		}
	}

	return activities, nil
}

// GetActivityGrades obtiene las calificaciones de una actividad
func (c *Client) GetActivityGrades(activityID int) ([]models.Grade, error) {
	// Esta función necesitará ajustarse según la API real de NeoLMS
	// Por ahora retorna un slice vacío
	return []models.Grade{}, nil
}
