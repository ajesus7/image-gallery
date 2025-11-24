//go:build seed
// +build seed

package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"guitar-maestro-backend/database"
	"guitar-maestro-backend/models"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func main() {
	// Connect to MongoDB
	err := database.Connect()
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}
	defer database.Disconnect()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Sample notes to insert
	sampleNotes := []models.Note{
		{Note: "C"},
		{Note: "D"},
		{Note: "E"},
		{Note: "F"},
		{Note: "G"},
		{Note: "A"},
		{Note: "B"},
		{Note: "Welcome to GuitarTrainer!"},
		{Note: "Learn guitar chords and scales"},
	}

	// Insert sample notes
	var insertedIDs []primitive.ObjectID
	for _, note := range sampleNotes {
		result, err := database.NotesCollection.InsertOne(ctx, note)
		if err != nil {
			log.Printf("Failed to insert note '%s': %v", note.Note, err)
			continue
		}
		insertedIDs = append(insertedIDs, result.InsertedID.(primitive.ObjectID))
		fmt.Printf("✓ Inserted note: %s (ID: %s)\n", note.Note, result.InsertedID.(primitive.ObjectID).Hex())
	}

	fmt.Printf("\n✅ Successfully inserted %d notes into the database!\n", len(insertedIDs))
}

