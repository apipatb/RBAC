package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"sync"
)

// Role represents user roles
type Role string

const (
	RoleAdmin   Role = "admin"
	RoleManager Role = "manager"
	RoleUser    Role = "user"
)

// User represents a user in the system
type User struct {
	Username string
	Password string
	Role     Role
}

// Session stores user sessions
type Session struct {
	Username string
	Role     Role
}

var (
	// Mock database of users
	users = map[string]User{
		"admin": {
			Username: "admin",
			Password: "admin123",
			Role:     RoleAdmin,
		},
		"manager": {
			Username: "manager",
			Password: "manager123",
			Role:     RoleManager,
		},
		"user": {
			Username: "user",
			Password: "user123",
			Role:     RoleUser,
		},
	}

	// Sessions storage
	sessions = make(map[string]Session)
	mu       sync.RWMutex
)

// RBAC middleware to check role permissions
func requireRole(allowedRoles ...Role) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie("session")
			if err != nil {
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}

			mu.RLock()
			session, exists := sessions[cookie.Value]
			mu.RUnlock()

			if !exists {
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}

			// Check if user's role is in allowed roles
			hasPermission := false
			for _, role := range allowedRoles {
				if session.Role == role {
					hasPermission = true
					break
				}
			}

			if !hasPermission {
				http.Error(w, "403 - Forbidden: You don't have permission to access this resource", http.StatusForbidden)
				return
			}

			next(w, r)
		}
	}
}

// Login page handler
func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		tmpl := template.Must(template.ParseFiles("templates/login.html"))
		tmpl.Execute(w, nil)
		return
	}

	if r.Method == "POST" {
		username := r.FormValue("username")
		password := r.FormValue("password")

		user, exists := users[username]
		if !exists || user.Password != password {
			tmpl := template.Must(template.ParseFiles("templates/login.html"))
			tmpl.Execute(w, map[string]string{"Error": "Invalid username or password"})
			return
		}

		// Create session
		sessionID := fmt.Sprintf("%s-%d", username, len(sessions))
		mu.Lock()
		sessions[sessionID] = Session{
			Username: user.Username,
			Role:     user.Role,
		}
		mu.Unlock()

		http.SetCookie(w, &http.Cookie{
			Name:  "session",
			Value: sessionID,
			Path:  "/",
		})

		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
	}
}

// Dashboard handler
func dashboardHandler(w http.ResponseWriter, r *http.Request) {
	cookie, _ := r.Cookie("session")
	mu.RLock()
	session := sessions[cookie.Value]
	mu.RUnlock()

	tmpl := template.Must(template.ParseFiles("templates/dashboard.html"))
	tmpl.Execute(w, session)
}

// Admin only page
func adminHandler(w http.ResponseWriter, r *http.Request) {
	cookie, _ := r.Cookie("session")
	mu.RLock()
	session := sessions[cookie.Value]
	mu.RUnlock()

	tmpl := template.Must(template.ParseFiles("templates/admin.html"))
	tmpl.Execute(w, session)
}

// Manager and Admin page
func managerHandler(w http.ResponseWriter, r *http.Request) {
	cookie, _ := r.Cookie("session")
	mu.RLock()
	session := sessions[cookie.Value]
	mu.RUnlock()

	tmpl := template.Must(template.ParseFiles("templates/manager.html"))
	tmpl.Execute(w, session)
}

// Public page (all authenticated users)
func userHandler(w http.ResponseWriter, r *http.Request) {
	cookie, _ := r.Cookie("session")
	mu.RLock()
	session := sessions[cookie.Value]
	mu.RUnlock()

	tmpl := template.Must(template.ParseFiles("templates/user.html"))
	tmpl.Execute(w, session)
}

// Logout handler
func logoutHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session")
	if err == nil {
		mu.Lock()
		delete(sessions, cookie.Value)
		mu.Unlock()
	}

	http.SetCookie(w, &http.Cookie{
		Name:   "session",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// Home page
func homeHandler(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("templates/home.html"))
	tmpl.Execute(w, nil)
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/login", loginHandler)
	http.HandleFunc("/logout", logoutHandler)

	// Protected routes with RBAC
	http.HandleFunc("/dashboard", requireRole(RoleAdmin, RoleManager, RoleUser)(dashboardHandler))
	http.HandleFunc("/admin", requireRole(RoleAdmin)(adminHandler))
	http.HandleFunc("/manager", requireRole(RoleAdmin, RoleManager)(managerHandler))
	http.HandleFunc("/user", requireRole(RoleAdmin, RoleManager, RoleUser)(userHandler))

	fmt.Println("🚀 RBAC Web Server starting on http://localhost:8080")
	fmt.Println("👤 Login credentials:")
	fmt.Println("   Admin    - username: admin    password: admin123")
	fmt.Println("   Manager  - username: manager  password: manager123")
	fmt.Println("   User     - username: user     password: user123")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
