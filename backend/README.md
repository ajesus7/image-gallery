# GuitarTrainer Backend

A Go backend API for the GuitarTrainer application using Gin framework and MongoDB.

## Prerequisites

- Go 1.21 or higher
- MongoDB (local or remote instance)

## Setup

1. Install dependencies:

```bash
go mod download
```

2. Set up environment variables:

   - Copy `.env.example` to `.env` (or set environment variables)
   - Update `MONGODB_URI` if your MongoDB instance is not running on localhost:27017
   - Update `MONGODB_DATABASE` if you want a different database name
   - Update `PORT` if you want to run on a different port (default: 8080)

3. Make sure MongoDB is running:

```bash
# If using local MongoDB
mongod
```

4. Run the server:

```bash
go run main.go
```

The server will start on `http://localhost:8080` (or the port specified in your environment).

## API Endpoints

### Health Check

- `GET /health` - Check if the server is running

### Notes

- `GET /api/notes` - Get all notes
- `GET /api/notes/:id` - Get a specific note by ID
- `POST /api/notes` - Create a new note
  ```json
  {
    "note": "Your note content here"
  }
  ```
- `PUT /api/notes/:id` - Update an existing note
  ```json
  {
    "note": "Updated note content"
  }
  ```
- `DELETE /api/notes/:id` - Delete a note by ID

## Project Structure

```
backend/
├── database/
│   └── database.go      # MongoDB connection logic
├── handlers/
│   └── note_handler.go  # Note CRUD handlers
├── models/
│   └── note.go          # Note model definition
├── main.go              # Server entry point
├── go.mod               # Go module dependencies
└── README.md            # This file
```

## Development

To run in development mode with auto-reload, you can use tools like:

- [air](https://github.com/cosmtrek/air)
- [CompileDaemon](https://github.com/githubnemo/CompileDaemon)

Example with air:

```bash
go install github.com/cosmtrek/air@latest
air
```
