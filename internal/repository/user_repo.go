package repository

import (
	"context"
	"log"
	"sms-store/internal/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type MessageRepo struct {
	mongoCollection *mongo.Collection
}

func NewMessageRepo(db *mongo.Collection) *MessageRepo {
	return &MessageRepo{
		mongoCollection: db,
	}
}

//	func (r *MessageRepo) InsertMsg(ctx context.Context,msg model.Msg) error {
//		_, err := r.mongoCollection.InsertOne(ctx, msg)
//		return err
//	}

func (r *MessageRepo) InsertMsg(ctx context.Context, msg model.Msg) error {
	res, err := r.mongoCollection.InsertOne(ctx, msg)
	if err != nil {
		return err
	}

	log.Println("Mongo insert success | ID:", res.InsertedID)
	return nil
}

// func (r *MessageRepo) RetreiveById(ctx context.Context, userId string) ([]model.Msg, error) {
// 	filter := bson.M{"userId": userId}

// 	cursor, err := r.mongoCollection.Find(ctx, filter)
// 	if err != nil {
// 		return nil, err
// 	}
// 	defer cursor.Close(ctx)

// 	var result []model.Msg
// 	if err := cursor.All(ctx, &result); err != nil {
// 		return nil, err
// 	}
// 	return result, nil
// }

func (r *MessageRepo) RetreiveById(ctx context.Context, userID string) ([]model.Msg, error) {
	var messages []model.Msg
	filter := bson.M{"userid": userID}

	log.Printf("getting messages of : +%v",filter)

	cursor, err := r.mongoCollection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	for cursor.Next(ctx) {
		var msg model.Msg
		if err := cursor.Decode(&msg); err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}
	return messages, nil
}
