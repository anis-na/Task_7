package data

import (
	"TASK/models"
	"context"
	"fmt"
	"time"

	"github.com/dgrijalva/jwt-go"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

var Secret = []byte("qwerty")

type User_service struct {
	db *mongo.Database
}

func New_user_service() (*User_service, error) {
	var user_srv = User_service{}
	clientOptions := options.Client().ApplyURI("mongodb://localhost:27017")
	client, err := mongo.Connect(context.TODO(), clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed connection to the database")
	}
	err = client.Ping(context.TODO(), nil)
	if err != nil {
		return nil, fmt.Errorf("database not responding")
	}
	user_srv.db = client.Database("TaskManagerMongodb")
	return &user_srv, nil
}

func (serv *User_service) GetUser(username string) (*models.User, error) {
	collection := serv.db.Collection("users")
	var user models.User
	err := collection.FindOne(context.TODO(), bson.D{{Key: "username", Value: username}}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("user does not exist")
		} else {
			return nil, fmt.Errorf("failed accessing the database")
		}

	}
	return &user, nil
}
func (serv *User_service) AddUser(user models.User) error {
	collection := serv.db.Collection("users")
	existinguser, _ := serv.GetUser(user.Username)
	if existinguser != nil {
		return fmt.Errorf("user with this username already exists")
	}
	_, err := collection.InsertOne(context.TODO(), user)
	if err != nil {
		return fmt.Errorf("failed accessing the database")
	}
	return nil
}

type UserCredentials struct {
	Username string `bson:"username" json:"username"`
	Password string `bson:"password" json:"password"`
}

func (serv *User_service) Register(request UserCredentials) error {
	collection := serv.db.Collection("users")
	count, err := collection.CountDocuments(context.TODO(), bson.D{})
	if err != nil {
		return fmt.Errorf("failed accessing the database")
	}
	isAdmin := false
	if count == 0 {
		isAdmin = true
	}
	user := models.User{Username: request.Username, IsAdmin: isAdmin}
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("internal error")
	}
	user.Password = string(hashedPassword)
	err = serv.AddUser(user)
	return err
}

func (serv *User_service) Login(request UserCredentials) (string, error) {
	existinguser, err := serv.GetUser(request.Username)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(existinguser.Password), []byte(request.Password)) != nil {
		return "", fmt.Errorf("invalid user name or password")
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":  existinguser.ID,
		"username": existinguser.Username,
		"isAdmin":  existinguser.IsAdmin,
		"exp":      time.Now().Add(72 * time.Hour).Unix(),
	})
	jwttoken, err := token.SignedString(Secret)
	if err != nil {
		return "", fmt.Errorf("internal error")
	}
	return jwttoken, nil
}

func (serv *User_service) Promote(username string) error { //i am assuming that the it will be done through username
	collection := serv.db.Collection("users")
	result, err := collection.UpdateOne(context.TODO(), bson.D{{Key: "username", Value: username}}, bson.D{
		{Key: "$set", Value: bson.D{{Key: "is_admin", Value: true}}},
	})
	if err != nil {
		return fmt.Errorf("failed accessing the database")
	}
	if result.MatchedCount == 0 {
		return fmt.Errorf("user not found")
	}
	return nil

}
func (serv *User_service) Disconnect2() error {
	err := serv.db.Client().Disconnect(context.TODO())
	if err != nil {
		return fmt.Errorf("failed deconnection from the database")
	}
	return nil
}
