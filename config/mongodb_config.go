package config

import (
	"cloud_music/global"
	"context"
	"fmt"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/event"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"log"
	"time"
)

func initMongodb() {
	commandMonitor := &event.CommandMonitor{
		Succeeded: func(ctx context.Context, event *event.CommandSucceededEvent) {
			log.Printf("MongoDB Command Succeeded: %s | Duration: %d ns\n",
				event.CommandName, event.DurationNanos)
		},
		Failed: func(ctx context.Context, event *event.CommandFailedEvent) {
			log.Printf("MongoDB Command Failed: %s | Duration: %d ns | Error: %v\n",
				event.CommandName, event.DurationNanos, event.Failure)
		},
	}
	client, err := mongo.Connect(context.Background(),
		options.Client().ApplyURI(Config.Mongodb.Uri).
			SetMonitor(commandMonitor).
			SetConnectTimeout(time.Duration(Config.Mongodb.ConnectTimeout)*time.Second))
	if err != nil {
		fmt.Fprintf(logFile, "Cannot connect to mongodb: %v\n", err)
	}
	db := client.Database(Config.Mongodb.Db)
	err = db.CreateCollection(context.Background(), "music_comment")
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			global.Logger.Info("Collection music_comment already exists")
		}
		fmt.Fprintf(logFile, "Cannot create collection: %v\n", err)
	}
	indexModel := []mongo.IndexModel{
		{Keys: bson.D{
			{"linked_id", 1},
		}},
		{Keys: bson.D{
			{"created_at", -1},
		}},
	}
	_, err = db.Collection("music_comment").Indexes().CreateMany(context.Background(), indexModel)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			global.Logger.Info("Index music_comment already exists")
		}
		fmt.Fprintf(logFile, "Cannot create index: %v\n", err)
	}
	global.MongodbClient = db
}
