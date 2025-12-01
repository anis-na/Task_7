package data

import (
	"TASK/models"
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Task_service struct {
	db *mongo.Database
}

func New_task_service() (*Task_service, error) {
	task_service := Task_service{}
	ClientOpttions := options.Client().ApplyURI("mongodb://localhost:27017")

	Client, err := mongo.Connect(context.TODO(), ClientOpttions)
	if err != nil {
		return nil, fmt.Errorf("failed connection to the database")
	}
	err = Client.Ping(context.TODO(), nil)
	if err != nil {
		return nil, fmt.Errorf("database not responding")
	}
	task_service.db = Client.Database("TaskManagerMongodb")
	return &task_service, nil
}

func (serv *Task_service) GetAllTasks() ([]models.Task, error) {

	collection := serv.db.Collection("Tasks")
	cur, err := collection.Find(context.TODO(), bson.D{}, options.Find())
	if err != nil {
		return []models.Task{}, fmt.Errorf("failed accessing the database")
	}

	tasks := []models.Task{}
	for cur.Next(context.TODO()) {
		var task models.Task
		err = cur.Decode(&task)
		if err != nil {
			return []models.Task{}, fmt.Errorf("failed accessing the database")
		}
		tasks = append(tasks, task)
	}
	if err = cur.Err(); err != nil {
		return []models.Task{}, fmt.Errorf("failed accessing the database")
	}
	cur.Close(context.TODO())
	return tasks, nil
}

func (serv *Task_service) GetTask(id string) (models.Task, error) {
	collection := serv.db.Collection("Tasks")

	var task models.Task
	err := collection.FindOne(context.TODO(), bson.D{{Key: "id", Value: id}}).Decode(&task)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return task, fmt.Errorf("the task you are looking for does not exist")
		} else {
			return task, fmt.Errorf("failed accessing the database")
		}
	}
	return task, nil
}

func (serv *Task_service) DeleteTask(id string) error {
	collection := serv.db.Collection("Tasks")
	deleteresult, err := collection.DeleteOne(context.TODO(), bson.D{{Key: "id", Value: id}})
	if err != nil {
		return fmt.Errorf("failed accessing the database")
	}
	if deleteresult.DeletedCount == 0 {
		return fmt.Errorf("the task you are looking for does not exist")
	}
	return nil
}

func (serv *Task_service) AddTask(task models.Task) error {
	collection := serv.db.Collection("Tasks")
	existing, _ := serv.GetTask(task.ID)
	if existing.ID != "" {
		return fmt.Errorf("task with this ID already exists")
	}
	_, err := collection.InsertOne(context.TODO(), task)
	if err != nil {
		return fmt.Errorf("failed accessing the database")
	}
	return nil
}

func (serv *Task_service) UpdateTask(task models.Task) error {
	collection := serv.db.Collection("Tasks")
	result, err := collection.UpdateOne(context.TODO(), bson.M{"id": task.ID}, bson.M{"$set": task})
	if err != nil {
		return fmt.Errorf("failed accessing the database")
	}
	if result.MatchedCount == 0 {
		return fmt.Errorf("the task you are looking for does not exist")
	}
	return nil
}

func (serv *Task_service) Disconnect1() error {
	err := serv.db.Client().Disconnect(context.TODO())
	if err != nil {
		return fmt.Errorf("failed deconnection from the database")
	}
	return nil
}
