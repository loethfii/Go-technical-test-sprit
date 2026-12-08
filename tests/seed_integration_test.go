package tests

import (
	"context"
	"golang.org/x/crypto/bcrypt"
	"testing"
	"time"
	"user-management-go/ent/user"
	"user-management-go/repositories"
	"user-management-go/seeds"
	"user-management-go/services"
)

func TestLocalSeedIsIdempotent(t *testing.T) {
	client := integrationClient(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 8, 2, 0, 0, 0, time.UTC)
	if err := seeds.Local(ctx, client, now); err != nil {
		t.Fatal(err)
	}
	original, err := client.Booking.Get(ctx, seeds.BookingID)
	if err != nil {
		t.Fatal(err)
	}
	auth := &services.AuthService{Repo: repositories.NewReferences(client), Config: services.AuthConfig{Secret: []byte("local-seed-test-secret-at-least-32-bytes"), TTL: time.Hour, Issuer: "test"}}
	for _, account := range []struct{ email, password, role string }{{seeds.AdminEmail, seeds.AdminPassword, "ADMIN"}, {seeds.UserEmail, seeds.UserPassword, "USER"}} {
		result, err := auth.Login(ctx, account.email, account.password)
		if err != nil {
			t.Fatal(err)
		}
		if string(result.User.Role) != account.role {
			t.Fatalf("seeded account %s has wrong role", account.email)
		}
	}
	hash, err := services.HashPassword("ChangedPass123!")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.User.UpdateOneID(seeds.AdminID).SetFullName("Changed Admin").SetPasswordHash(hash).Save(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Room.UpdateOneID(seeds.RoomID).SetName("Changed Room").Save(ctx); err != nil {
		t.Fatal(err)
	}
	if err := seeds.Local(ctx, client, now.Add(48*time.Hour)); err != nil {
		t.Fatalf("rerun seed: %v", err)
	}
	checks := []struct {
		name     string
		count    func(context.Context) (int, error)
		expected int
	}{
		{"users", client.User.Query().Count, 2}, {"rooms", client.Room.Query().Count, 1},
		{"series", client.BookingSeries.Query().Count, 1}, {"bookings", client.Booking.Query().Count, 1},
		{"histories", client.BookingHistory.Query().Count, 1}, {"notifications", client.Notification.Query().Count, 1},
	}
	for _, check := range checks {
		n, err := check.count(ctx)
		if err != nil || n != check.expected {
			t.Fatalf("%s count: %d, err=%v", check.name, n, err)
		}
	}
	admin, err := client.User.Get(ctx, seeds.AdminID)
	if err != nil {
		t.Fatal(err)
	}
	if admin.FullName != "Changed Admin" || bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte("ChangedPass123!")) != nil {
		t.Fatal("seed rerun overwrote admin edits")
	}
	room, err := client.Room.Get(ctx, seeds.RoomID)
	if err != nil {
		t.Fatal(err)
	}
	if room.Name != "Changed Room" {
		t.Fatal("seed rerun overwrote room edits")
	}
	booking, err := client.Booking.Get(ctx, seeds.BookingID)
	if err != nil {
		t.Fatal(err)
	}
	if !booking.StartsAt.Equal(original.StartsAt) {
		t.Fatal("seed rerun moved an existing booking")
	}
}
func TestLocalSeedDoesNotPromoteExistingAccount(t *testing.T) {
	client := integrationClient(t)
	ctx := context.Background()
	hash, err := services.HashPassword("ExistingPass123!")
	if err != nil {
		t.Fatal(err)
	}
	existing, err := client.User.Create().SetFullName("Existing User").SetEmail(seeds.UserEmail).SetPasswordHash(hash).Save(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := seeds.Local(ctx, client, time.Now()); err == nil {
		t.Fatal("seed should reject email belonging to a different ID")
	}
	count, err := client.User.Query().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatal("failed seed was not rolled back")
	}
	saved, err := client.User.Get(ctx, existing.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Role != user.RoleUSER || saved.PasswordHash != hash {
		t.Fatal("existing account was changed")
	}
	count, err = client.Room.Query().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("failed seed left partial room data")
	}
}
