package mongo

import (
	"Student-Management/config"
	"Student-Management/logger"
	"context"
	"go.uber.org/zap"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	db        *mongo.Database
	errMongo  error
	mongoOnce sync.Once
)

func InitMongo(cfg *config.Config) (*mongo.Database, error) {

	mongoOnce.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		clientOpts := options.Client().ApplyURI(cfg.MongoURI)
		client, err := mongo.Connect(ctx, clientOpts)
		if err != nil {
			errMongo = err
		}

		if err := client.Ping(ctx, nil); err != nil {
			errMongo = err
		}

		logger.L().Info("Connected MongoDB", zap.String("db", cfg.MongoDBName))

		db = client.Database(cfg.MongoDBName)
	})

	return db, errMongo
}

func GetMongoDB() *mongo.Database {
	return db
}
