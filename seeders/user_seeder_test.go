package seeders

import "testing"

func TestAdminCredentials(t *testing.T) {
	t.Setenv("SEED_ADMIN_EMAIL", "")
	t.Setenv("SEED_ADMIN_PASSWORD", "")
	email, pw, generated, err := adminCredentials()
	if err != nil || email != "admin@gmail.com" || !generated || len(pw) < 16 || pw == "admin123" {
		t.Fatalf("unexpected generated creds: %q %q %v %v", email, pw, generated, err)
	}

	t.Setenv("SEED_ADMIN_EMAIL", "root@example.com")
	t.Setenv("SEED_ADMIN_PASSWORD", "from-env-secret")
	email, pw, generated, err = adminCredentials()
	if err != nil || email != "root@example.com" || pw != "from-env-secret" || generated {
		t.Fatalf("unexpected env creds: %q %q %v %v", email, pw, generated, err)
	}
}
