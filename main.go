package main

import (
	"html/template"
	"net/http"
	"strconv"
)

type User struct {
	ID    int
	Name  string
	Email string
}

var users = []User{
	{1, "Alice", "alice@example.com"},
	{2, "Bob", "bob@example.com"},
}

var templates = template.Must(template.ParseGlob("./templates/*.html"))

func main() {
	println("Working directory:", http.Dir("."))

	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/create", createHandler)
	http.HandleFunc("/store", storeHandler)
	http.HandleFunc("/edit", editHandler)
	http.HandleFunc("/update", updateHandler)
	http.HandleFunc("/delete", deleteHandler)

	println("✅ Server running at: http://localhost:8090")
	err := http.ListenAndServe(":8090", nil)
	if err != nil {
		println("❌ Error:", err.Error())
	}
}

// Show all users
func indexHandler(w http.ResponseWriter, r *http.Request) {
	err := templates.ExecuteTemplate(w, "index.html", users)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// Show create form
func createHandler(w http.ResponseWriter, r *http.Request) {
	templates.ExecuteTemplate(w, "create.html", nil)
}

// Store new user
func storeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		name := r.FormValue("name")
		email := r.FormValue("email")
		id := len(users) + 1
		users = append(users, User{ID: id, Name: name, Email: email})
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

// Edit form
func editHandler(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.URL.Query().Get("id"))
	for _, user := range users {
		if user.ID == id {
			templates.ExecuteTemplate(w, "edit.html", user)
			return
		}
	}
	http.NotFound(w, r)
}

// Update user
func updateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		id, _ := strconv.Atoi(r.FormValue("id"))
		for i, u := range users {
			if u.ID == id {
				users[i].Name = r.FormValue("name")
				users[i].Email = r.FormValue("email")
			}
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

// Delete user
func deleteHandler(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.URL.Query().Get("id"))
	for i, u := range users {
		if u.ID == id {
			users = append(users[:i], users[i+1:]...)
			break
		}
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
