package db

import "github.com/cfung89/stmate/internal/model"

func CreateDefaultUser() *model.User {
	user := model.NewUser(
		"User Name",
		"weeeee@example.com",
		"apasswordyouwillNeVErguess",
	)

	return user
}
