package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

var CountID int = 1

type User struct {
	ID   int    `json:"id"`
    Name string `json:"name"`
    Age  int    `json:"age"`
}

type Store struct {
	users map[int]User
	mutex sync.RWMutex
	nextID int
}

func (s * Store) CreateUser(name string, age int) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	user := User{
		ID: s.nextID,
		Name: name,
		Age: age,
	}

	s.users[s.nextID] = user
	s.nextID++

}

func (s * Store) GetUser(id int) (User, bool) {
	
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	user, ok := s.users[id]

	return user, ok

}

func NewStore() *Store {
	return &Store{
		users: make(map[int]User),
		nextID: 1,
	}
}

type Server struct {
	store * Store
}

func (srv * Server)CreateUserHandler(w http.ResponseWriter, r *http.Request) {
	
}

func MethodPOST (w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1048576)

	var user User

	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&user)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	CreateUser(user.Name, user.Age)

	w.WriteHeader(http.StatusOK)
}

func MethodGet ( )



func main() {

}