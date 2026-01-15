package model

import "time"

type Msg struct {
	UserId      string    `json:"userid,omitempty" bson:"userid"`
	PhoneNumber string    `json:"phonenumber,omitempty" bson:"phonenumber"`
	Message     string    `json:"message,omitempty" bson:"message"`
	Status      string    `json:"status,omitempty" bson:"status"`
	CreatedAt   time.Time `json:"created_at" bson:"createdAt"`
}
