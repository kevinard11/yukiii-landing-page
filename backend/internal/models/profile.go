package models

// Profile merepresentasikan data profil.
type Profile struct {
	Hobbies string `json:"hobbies"`
	Phone   string `json:"phone"`
	Job     string `json:"job"`
}
