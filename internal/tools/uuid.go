package tools

import "github.com/google/uuid"

func ConvertStringToUUID(s string) (uuid.UUID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return uuid.Nil, err
	}

	return id, nil
}

func ValidateUUID(s string) bool {
	err := uuid.Validate(s)
	return err == nil
}
