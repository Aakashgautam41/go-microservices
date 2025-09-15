package main

import (
	"encoding/json"
	"log"
	"net/http"
	"fmt"
	"github.com/hashicorp/go-memdb"
)

type User struct{
	ID string `json:"id"`
	Name string `json:"name"`
	Email string `json:"email"`
}

var db *memdb.MemDB

func main() {
	// Define schema
	schema := &memdb.DBSchema{
		Tables: map[string]*memdb.TableSchema{
			"user": {
				Name: "user",
				Indexes: map[string]*memdb.IndexSchema{
					"id": {
						Name:    "id",
						Unique:  true,
						Indexer: &memdb.StringFieldIndex{Field: "ID"},
					},
				},
			},
		},
	}

	// Create a new DB
	var err error
	db, err = memdb.NewMemDB(schema)

	if err != nil{
		log.Fatal(err)
	}

	//Routes
	http.HandleFunc("/users", createUserHandler)
	http.HandleFunc("/users/", getUserHandler)

	fmt.Println("User service running on : 8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}

// POST /users
func createUserHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    var user User
    if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    txn := db.Txn(true)
    if err := txn.Insert("user", &user); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        txn.Abort()
        return
    }
    txn.Commit()

    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(user)
}

// GET /users/{id}
func getUserHandler(w http.ResponseWriter, r *http.Request) {
    id := r.URL.Path[len("/users/"):]
    txn := db.Txn(false)
    raw, err := txn.First("user", "id", id)
    if err != nil || raw == nil {
        http.Error(w, "User not found", http.StatusNotFound)
        return
    }
    user := raw.(*User)
    json.NewEncoder(w).Encode(user)
}

