package api

import "testing"

// Tes integrasi (C8): rute HTTP yang sama dengan api_test.go, tetapi di atas PostgreSQL asli dan migrasi goose.
// Dilewati bila DATABASE_URL_TEST tidak diatur.

func TestPostgresAuthFlow(t *testing.T)         { testAuthFlow(t, newPGServer) }
func TestPostgresCSRFAndCORS(t *testing.T)      { testCSRFAndCORS(t, newPGServer) }
func TestPostgresAuthorization(t *testing.T)    { testAuthorization(t, newPGServer) }
func TestPostgresProductLifecycle(t *testing.T) { testProductLifecycle(t, newPGServer) }
func TestPostgresShoppingFlow(t *testing.T)     { testShoppingFlow(t, newPGServer) }
func TestPostgresAccountEndpoints(t *testing.T) { testAccountEndpoints(t, newPGServer) }
func TestPostgresPromotionVerificationAndPreferences(t *testing.T) {
	testPromotionVerificationAndPreferences(t, newPGServer)
}
