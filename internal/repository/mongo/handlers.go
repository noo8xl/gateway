package mongo

import (
	"context"
	"time"

	"example.com/gateway/pkg/model"
)

func (svc *MongoService) InsertLog(dto *model.LoggerDto) error {

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	collection := svc.db.Collection("user-flow-logs")
	_, err := collection.InsertOne(ctx, dto)
	return err
}

// # GetLogByCustomerId -> get logs list by customer Id and sorted by desc timestamp
func (svc *MongoService) GetaListByCustomerId(id uint64) ([]*model.LoggerDto, error) {

	// var limit, offset int

	return nil, nil
}

// # -> getter list will be below

// func (db *MongoService) Get

// func (db *MongoService) getaLogList() ([]*model.LoggerDto, error) {

// 	return nil, nil
// }
