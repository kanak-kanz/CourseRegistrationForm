package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
)

// Course represents a university course
type Course struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Registration represents a student's course registration
type Registration struct {
	ID          string   `json:"id"`
	StudentName string   `json:"studentName"`
	StudentID   string   `json:"studentId"`
	Email       string   `json:"email"`
	Phone       string   `json:"phone"`
	Semester    string   `json:"semester"`
	Courses     []string `json:"courses"`
}

// In-memory data stores
var (
	coursesBySemester = map[string][]Course{
		"Sem 1": {
			{ID: "18ENG11", Name: "English"},
			{ID: "18MAT11", Name: "Engineering Mathematics - I"},
			{ID: "18PHY12", Name: "Engineering Physics"},
			{ID: "18ELE13", Name: "Basic Electrical Engineering"},
			{ID: "18CIV14", Name: "Elements of Civil Engineering"},
		},
		"Sem 2": {
			{ID: "18CHE22", Name: "Engineering Chemistry"},
			{ID: "18CPS23", Name: "C Programming for Problem Solving"},
			{ID: "18ELN24", Name: "Basic Electronics"},
			{ID: "18ME25", Name: "Elements of Mechanical Engineering"},
			{ID: "18MAT21", Name: "Engineering Mathematics - II"},
		},
		"Sem 3": {
			{ID: "18CS32", Name: "Data Structures and Applications"},
			{ID: "18CS33", Name: "Analog and Digital Electronics"},
			{ID: "18CS34", Name: "Computer Organization"},
			{ID: "18CS35", Name: "Software Engineering"},
			{ID: "18CS36", Name: "Discrete Mathematical Structures"},
		},
		"Sem 4": {
			{ID: "18CS42", Name: "Design and Analysis of Algorithms"},
			{ID: "18CS43", Name: "Operating Systems"},
			{ID: "18CS44", Name: "Microcontroller and Embedded Systems"},
			{ID: "18CS45", Name: "Object Oriented Concepts"},
			{ID: "18CS46", Name: "Data Communication"},
		},
		"Sem 5": {
			{ID: "18CS51", Name: "Management and Entrepreneurship for IT Industry"},
			{ID: "18CS52", Name: "Computer Networks and Security"},
			{ID: "18CS53", Name: "Database Management System"},
			{ID: "18CS54", Name: "Automata theory and Computability"},
			{ID: "18CS55", Name: "Application Development using Python"},
		},
		"Sem 6": {
			{ID: "18CS61", Name: "System Software and Compilers"},
			{ID: "18CS62", Name: "Computer Graphics and Visualization"},
			{ID: "18CS63", Name: "Web Technology and its applications"},
			{ID: "18CS641", Name: "Data Mining and Data Warehousing"},
			{ID: "18CS651", Name: "Mobile Application Development"},
		},
		"Sem 7": {
			{ID: "18CS71", Name: "Artificial Intelligence and Machine Learning"},
			{ID: "18CS72", Name: "Big Data and Analytics"},
			{ID: "18CS734", Name: "User Interface Design"},
			{ID: "18CS745", Name: "Robotic Process Automation Design"},
			{ID: "18CS751", Name: "Introduction to Cyber Security"},
		},
		"Sem 8": {
			{ID: "18CS81", Name: "Internet of Things"},
			{ID: "18CS82X", Name: "Professional Elective 4"},
			{ID: "18CS8P", Name: "Project Work Stage-2"},
			{ID: "18CSS", Name: "Technical Seminar"},
			{ID: "18INT", Name: "Internship"},
		},
	}

	registrations  = map[string]Registration{}
	registrationMu sync.RWMutex
	regFile        = "registrations.json"
)

func init() {
	loadRegistrations()
}

// loadRegistrations reads registrations from the JSON file at startup
func loadRegistrations() {
	registrationMu.Lock()
	defer registrationMu.Unlock()

	file, err := os.Open(regFile)
	if err != nil {
		if os.IsNotExist(err) {
			// File doesn't exist yet, that's fine
			return
		}
		fmt.Println("Error reading registrations file:", err)
		return
	}
	defer file.Close()

	byts, err := io.ReadAll(file)
	if err != nil {
		fmt.Println("Error reading bytes from file:", err)
		return
	}
	
	if len(byts) == 0 {
		return
	}

	if err := json.Unmarshal(byts, &registrations); err != nil {
		fmt.Println("Error parsing registrations JSON:", err)
	}
}

// saveRegistrations writes the map to the JSON file
func saveRegistrations() error {
	byts, err := json.MarshalIndent(registrations, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(regFile, byts, 0644)
}

// isValidEmail checks if the string is a valid email format
func isValidEmail(email string) bool {
	regex := `.+@.+\..+`
	matched, _ := regexp.MatchString(regex, email)
	return matched
}

// isValidStudentID checks if the ID matches format like 4SO23CS111
func isValidStudentID(id string) bool {
	// e.g., Digit(1) + Letters(2) + Digits(2) + Letters(2) + Digits(3) format is common
	// Let's use a more flexible alphanumeric format so we don't block legitimate IDs:
	// 4SO23CS111 is 10 alphanumeric characters. We'll simply check for 10 alphanumeric chars.
	regex := `^[a-zA-Z0-9]{10}$`
	matched, _ := regexp.MatchString(regex, id)
	return matched
}

// isValidPhone checks if the string is a valid Indian mobile format (10 digits optionally with +91)
func isValidPhone(phone string) bool {
	regex := `^(?:\+91|91)?[6-9]\d{9}$`
	matched, _ := regexp.MatchString(regex, phone)
	return matched
}

// GetCoursesHandler handles GET /api/courses
func GetCoursesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	semester := r.URL.Query().Get("semester")

	w.Header().Set("Content-Type", "application/json")

	if semester == "" {
		// Provide an empty array if no semester is passed
		json.NewEncoder(w).Encode([]Course{})
		return
	}

	semesterCourses, exists := coursesBySemester[semester]
	if !exists {
		// Return 404 if the semester is invalid
		http.Error(w, "Semester not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(semesterCourses)
}

// RegisterHandler handles POST /api/register
func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	var reg Registration
	if err := json.NewDecoder(r.Body).Decode(&reg); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"message": "Invalid request payload", "status": "error"})
		return
	}

	// 1. Validation: No empty fields
	if strings.TrimSpace(reg.StudentName) == "" || strings.TrimSpace(reg.StudentID) == "" ||
		strings.TrimSpace(reg.Email) == "" || strings.TrimSpace(reg.Phone) == "" || strings.TrimSpace(reg.Semester) == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"message": "All fields are required.", "status": "error"})
		return
	}

	// 2. Validation: Student ID must be 10 alphanumeric characters format
	if !isValidStudentID(reg.StudentID) {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"message": "Student ID must be a valid 10-character alphanumeric ID (e.g. 4SO23CS111).", "status": "error"})
		return
	}

	// 2.5 Validation: Indian Phone Number format
	if !isValidPhone(reg.Phone) {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"message": "Phone number must be a valid 10-digit Indian mobile number format.", "status": "error"})
		return
	}

	// 3. Validation: Email must be valid format
	if !isValidEmail(reg.Email) {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"message": "Invalid email address format.", "status": "error"})
		return
	}

	// 4. Validation: At least 1 course selected
	courseCount := len(reg.Courses)
	if courseCount < 1 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"message": "You must select at least 1 course.", "status": "error"})
		return
	}

	// Create new entry
	registrationMu.Lock()
	defer registrationMu.Unlock()

	// Simplistic unique ID generator based on map length
	reg.ID = fmt.Sprintf("REG-%04d", len(registrations)+1)

	// Save to map
	registrations[reg.ID] = reg

	// Persist to file
	if err := saveRegistrations(); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"message": "Failed to save registration.", "status": "error"})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Success! " + reg.StudentName + ", your registration ID is " + reg.ID,
		"data":    reg,
	})
}

// GetRegistrationsHandler handles GET /api/registrations
func GetRegistrationsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	registrationMu.RLock()
	defer registrationMu.RUnlock()

	// Convert map to slice for clean JSON array response
	var list []Registration
	for _, reg := range registrations {
		list = append(list, reg)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list)
}
