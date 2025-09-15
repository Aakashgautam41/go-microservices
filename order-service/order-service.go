package main

import (
	"encoding/json"
	"fmt"
	"github.com/hashicorp/go-memdb"
	"io"
	"log"
	"net/http"
)

type Order struct {
    ID     string `json:"id"`
    UserID string `json:"userId"`
    Item   string `json:"item"`
}

var db *memdb.MemDB

func main(){

	// Define schema
    schema := &memdb.DBSchema{
        Tables: map[string]*memdb.TableSchema{
            "order": {
                Name: "order",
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

	var err error

	db, err = memdb.NewMemDB(schema)

	if err != nil{
		log.Fatal(err)
	}

	// Routes
    http.HandleFunc("/orders", createOrderHandler)
    http.HandleFunc("/orders/", getOrderHandler)

    fmt.Println("Order service running on :8082")
    log.Fatal(http.ListenAndServe(":8082", nil))

}

func createOrderHandler(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodPost{
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var order Order

	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

	// Call User Service to check user exists
    userResp, err := http.Get("http://localhost:8081/users/" + order.UserID)
    if err != nil || userResp.StatusCode != http.StatusOK {
        http.Error(w, "Invalid user", http.StatusBadRequest)
        return
    }

	io.Copy(io.Discard, userResp.Body) // drain response
    userResp.Body.Close()

	// Save order
    txn := db.Txn(true)
    if err := txn.Insert("order", &order); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        txn.Abort()
        return
    }
    txn.Commit()

    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(order)

}

// GET /orders/{id}
func getOrderHandler(w http.ResponseWriter, r *http.Request) {
    id := r.URL.Path[len("/orders/"):]
    txn := db.Txn(false)
    raw, err := txn.First("order", "id", id)
    if err != nil || raw == nil {
        http.Error(w, "Order not found", http.StatusNotFound)
        return
    }
    order := raw.(*Order)
    json.NewEncoder(w).Encode(order)
}

