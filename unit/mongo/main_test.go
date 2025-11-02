package mongo

import (
	"testing"

	"example.com/gateway/internal/repository/mongo"
	"github.com/joho/godotenv"
)

var (
	svc *mongo.MongoService
)

func TestInitializationMongo(t *testing.T) {

	err := godotenv.Load("../../../../.env")
	if err != nil {
		t.Fatalf("error loading .env file: %v", err)
	}

	svc := mongo.New()
	defer svc.Disconnect()
	if svc == nil {
		t.Fatal("got an empty service")
	}

}

func TestPingMongo(t *testing.T) {

	svc = mongo.New()
	defer svc.Disconnect()

	err := svc.Ping()
	if err != nil {
		t.Fatalf("got a mongo ping error : %v", err)
	}

}

func TestDisconnectMongo(t *testing.T) {
	err := svc.Disconnect()
	if err != nil {
		t.Fatalf("got a mongo disconnect error : %v", err)
	}
}
