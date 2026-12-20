package model

type Customer struct {
	FirstName     string `json:"fname" `
	LastName      string `json:"lname" `
	Email         string `json:"email" binding:"required,email"`
	PhoneNo       string `json:"phoneNo" binding:"required"`
	ProfileBase64 string `json:"profileBase64" binding:"required"`
	BirthDate     string `json:"birthdate" binding:"required"`
	OccuptionId   string `json:"OccuptionId" binding:"required"`
	GenderId      string `json:"genderId"`
}
