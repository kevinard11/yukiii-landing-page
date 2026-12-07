package models

// Profile merepresentasikan data profil.
type Profile struct {
	Hobbies string `json:"hobbies"`
	Phone   string `json:"phone"`
	Job     string `json:"job"`
}

// ProfilePatch membedakan field yang tidak dikirim dari nilai kosong untuk menghapus informasi.
type ProfilePatch struct {
	Hobbies *string `json:"hobbies,omitempty"`
	Phone   *string `json:"phone,omitempty"`
	Job     *string `json:"job,omitempty"`
}
