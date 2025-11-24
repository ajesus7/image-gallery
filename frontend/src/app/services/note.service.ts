import { Injectable, inject } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';

export interface Note {
  id: string;
  note: string;
}

@Injectable({
  providedIn: 'root'
})
export class NoteService {
  private http = inject(HttpClient);
  private apiUrl = 'http://localhost:8080/api';

  getAllNotes(): Observable<Note[]> {
    return this.http.get<Note[]>(`${this.apiUrl}/notes`);
  }

  getNoteById(id: string): Observable<Note> {
    return this.http.get<Note>(`${this.apiUrl}/notes/${id}`);
  }

  getNoteByValue(noteValue: string): Observable<Note> {
    return this.http.get<Note>(`${this.apiUrl}/notes/by-value/${noteValue}`);
  }

  createNote(note: { note: string }): Observable<Note> {
    return this.http.post<Note>(`${this.apiUrl}/notes`, note);
  }
}

