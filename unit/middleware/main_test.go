package middleware_test

import (
	"net/http"

	pb "example.com/gen/auth"
)

// const bufSize = 1024 * 1024

// // testHelper помогает управлять тестовым сервером и клиентом
// type testHelper struct {
// 	server   *grpc.Server
// 	client   pb.AuthServiceClient
// 	conn     *grpc.ClientConn
// 	listener *bufconn.Listener
// }

// Mock handler для тестирования
func mockHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func initMockAuthClientService() *pb.AuthServiceClient {

	return nil
}
