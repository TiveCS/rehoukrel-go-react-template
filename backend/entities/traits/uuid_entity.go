package traits

import (
	"github.com/google/uuid"

	"gorm.io/gorm"
)

type UUIDEntity struct {
	ID uuid.UUID `json:"id" gorm:"primaryKey;type:uuid;"`
}

func (u *UUIDEntity) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		u.ID = id
	}
	return nil
}
