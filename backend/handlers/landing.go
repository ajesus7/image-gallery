package handlers

import (
	"net/http"

	"guitar-maestro-backend/database"
	"guitar-maestro-backend/models"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// GetNoteByValue fetches a note by its note value (e.g., "C")
func GetNoteByValue(c *gin.Context) {
	noteValue := c.Param("noteId")

	var rawNote bson.M
	err := database.NotesCollection.FindOne(c.Request.Context(), bson.M{"note": noteValue}).Decode(&rawNote)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			c.JSON(http.StatusNotFound, gin.H{"error": "Note not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch note"})
		return
	}

	var id string
	if objID, ok := rawNote["_id"].(primitive.ObjectID); ok {
		id = objID.Hex()
	}
	
	var noteValueFromDB string
	if n, ok := rawNote["note"].(string); ok {
		noteValueFromDB = n
	}
	
	note := models.Note{
		ID:   id,
		Note: noteValueFromDB,
	}

	c.JSON(http.StatusOK, note)
}

