package models

// UserCredentials merepresentasikan data user credentials.
type UserCredentials struct {
	User         User
	PasswordHash string
}
