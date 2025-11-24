package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"guitar-maestro-backend/database"
	"guitar-maestro-backend/models"
)

// GetNotes retrieves all notes from the database
func GetNotes(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	collection := database.NotesCollection
	cursor, err := collection.Find(ctx, bson.M{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch notes"})
		return
	}
	defer cursor.Close(ctx)

	var notesRaw []bson.M
	if err = cursor.All(ctx, &notesRaw); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode notes"})
		return
	}

	var notes []models.Note
	for _, raw := range notesRaw {
		var id string
		if objID, ok := raw["_id"].(primitive.ObjectID); ok {
			id = objID.Hex()
		}
		
		var noteValue string
		if n, ok := raw["note"].(string); ok {
			noteValue = n
		}
		
		note := models.Note{
			ID:   id,
			Note: noteValue,
		}
		notes = append(notes, note)
	}

	c.JSON(http.StatusOK, notes)
}

// GetNote retrieves a single note by ID
func GetNote(c *gin.Context) {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid note ID"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	collection := database.NotesCollection
	var rawNote bson.M
	err = collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&rawNote)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			c.JSON(http.StatusNotFound, gin.H{"error": "Note not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch note"})
		return
	}

	var idString string
	if objID, ok := rawNote["_id"].(primitive.ObjectID); ok {
		idString = objID.Hex()
	}
	
	var noteValue string
	if n, ok := rawNote["note"].(string); ok {
		noteValue = n
	}
	
	note := models.Note{
		ID:   idString,
		Note: noteValue,
	}

	c.JSON(http.StatusOK, note)
}

// CreateNote creates a new note
func CreateNote(c *gin.Context) {
	var note models.Note
	if err := c.ShouldBindJSON(&note); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	collection := database.NotesCollection
	result, err := collection.InsertOne(ctx, note)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create note"})
		return
	}

	note.ID = result.InsertedID.(primitive.ObjectID).Hex()
	c.JSON(http.StatusCreated, note)
}

// UpdateNote updates an existing note
func UpdateNote(c *gin.Context) {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid note ID"})
		return
	}

	var note models.Note
	if err := c.ShouldBindJSON(&note); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	collection := database.NotesCollection
	update := bson.M{"$set": bson.M{"note": note.Note}}
	result, err := collection.UpdateOne(ctx, bson.M{"_id": objectID}, update)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update note"})
		return
	}

	if result.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Note not found"})
		return
	}

	note.ID = id
	c.JSON(http.StatusOK, note)
}

// DeleteNote deletes a note by ID
func DeleteNote(c *gin.Context) {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid note ID"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	collection := database.NotesCollection
	result, err := collection.DeleteOne(ctx, bson.M{"_id": objectID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete note"})
		return
	}

	if result.DeletedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Note not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Note deleted successfully"})
}
