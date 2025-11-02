package guards_test

import (
	"example.com/gateway/guards"
	"github.com/joho/godotenv"

	"testing"
)

func TestAuthGuard(t *testing.T) {

}

func TestAdminGuard(t *testing.T) {

	err := godotenv.Load("../../../../.env")
	if err != nil {
		t.Fatalf("error loading .env file: %v", err)
	}

	var status int
	invalidRole := "CUSTOMER"
	validRole := "ADMIN"
	validKey := "ALKJhbdab172ed#bncbai&*0182hgd"
	invalidKey := "testInvalidkey"

	status = guards.AdminGuard(invalidKey, invalidRole)
	if status != 403 {
		t.Fatalf("expected 403, got %d", status)
	}

	status = guards.AdminGuard(invalidKey, validRole)
	if status != 403 {
		t.Fatalf("expected 403, got %d", status)
	}

	status = guards.AdminGuard(validKey, invalidRole)
	if status != 403 {
		t.Fatalf("expected 403, got %d", status)
	}

	status = guards.AdminGuard(validKey, validRole)
	if status != 200 {
		t.Fatalf("expected 200, got %d", status)
	}

	status = guards.AdminGuard(validKey, validRole)
	if status != 200 {
		t.Fatalf("expected 200, got %d, because of empty .env variable", status)
	}

}
