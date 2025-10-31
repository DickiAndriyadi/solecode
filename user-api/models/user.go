package models

type User struct {
	ID    string `json:"id"` // id nya akan di isi dengan UUID
	Name  string `json:"name"`
	Email string `json:"email"`
}
