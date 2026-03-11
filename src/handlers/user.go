package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/yashodhanketkar/meapi/src/config"
	"github.com/yashodhanketkar/meapi/src/models"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func CreateUser(w http.ResponseWriter, r *http.Request) {
	var user models.CreateUser
	json.NewDecoder(r.Body).Decode(&user)

	collection := config.DB.Collection("users")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := collection.InsertOne(ctx, user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func GetUsers(w http.ResponseWriter, r *http.Request) {
	collection := config.DB.Collection("users")
	println("collection testing!")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cur, err := collection.Find(ctx, bson.M{})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	var users []models.User
	if err := cur.All(ctx, &users); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}
