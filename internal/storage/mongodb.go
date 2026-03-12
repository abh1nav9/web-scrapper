package storage

import (
	"context"
	"time"

	"web-scrapper/internal/models"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type MongoStorage struct {
	Client   *mongo.Client
	Database *mongo.Database
	Jobs     *mongo.Collection
}

func (m *MongoStorage) CreateJob(ctx context.Context, job *models.Job) (bson.ObjectID, error) {

	job.CreatedAt = time.Now()
	job.UpdatedAt = time.Now()

	result, err := m.Jobs.InsertOne(ctx, job)
	if err != nil {
		return bson.ObjectID{}, err
	}

	id := result.InsertedID.(bson.ObjectID)

	return id, nil
}

func (m *MongoStorage) GetJob(ctx context.Context, id bson.ObjectID) (*models.Job, error) {

	var job models.Job

	err := m.Jobs.FindOne(ctx, bson.M{"_id": id}).Decode(&job)
	if err != nil {
		return nil, err
	}

	return &job, nil
}

func (m *MongoStorage) ListJobs(ctx context.Context) ([]models.Job, error) {

	cursor, err := m.Jobs.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}

	defer cursor.Close(ctx)

	var jobs []models.Job

	for cursor.Next(ctx) {
		var job models.Job

		if err := cursor.Decode(&job); err != nil {
			return nil, err
		}

		jobs = append(jobs, job)
	}

	if err := cursor.Err(); err != nil {
		return nil, err
	}

	return jobs, nil
}

func NewMongoStorage(uri string, dbName string) (*MongoStorage, error) {

	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}

	db := client.Database(dbName)

	storage := &MongoStorage{
		Client:   client,
		Database: db,
		Jobs:     db.Collection("jobs"),
	}

	return storage, nil
}
