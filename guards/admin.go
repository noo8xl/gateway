package guards

import (
	"net/http"
	"os"
)

func AdminGuard(key string, role string) int {

	t := os.Getenv("ADMIN_ACCESS_KEY")
	if t == "" {
		return http.StatusExpectationFailed
	}

	if key != t {
		return http.StatusForbidden
	}

	// admin routes guard
	if role != "ADMIN" && role != "SUPERVISOR" {
		return http.StatusForbidden
	}
	return http.StatusOK

}
