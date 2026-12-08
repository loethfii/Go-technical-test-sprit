package repositories

import (
	"context"
	"github.com/google/uuid"
	"user-management-go/ent"
	"user-management-go/ent/booking"
	"user-management-go/ent/bookinghistory"
	"user-management-go/ent/bookingseries"
	"user-management-go/ent/room"
	"user-management-go/ent/user"
)

// References keeps relation checks in the storage layer; services decide who may link them.
type References struct{ client *ent.Client }

func NewReferences(client *ent.Client) *References { return &References{client} }
func (r *References) User(ctx context.Context, id uuid.UUID) (*ent.User, error) {
	return r.client.User.Query().Where(user.IDEQ(id), user.DeletedAtIsNil(), user.IsActive(true)).Only(ctx)
}
func (r *References) Room(ctx context.Context, id uuid.UUID) (*ent.Room, error) {
	return r.client.Room.Query().Where(room.IDEQ(id), room.DeletedAtIsNil(), room.IsActive(true)).Only(ctx)
}
func (r *References) Series(ctx context.Context, id uuid.UUID) (*ent.BookingSeries, error) {
	return r.client.BookingSeries.Query().Where(bookingseries.IDEQ(id), bookingseries.DeletedAtIsNil()).Only(ctx)
}
func (r *References) Booking(ctx context.Context, id uuid.UUID) (*ent.Booking, error) {
	return r.client.Booking.Query().Where(booking.IDEQ(id), booking.DeletedAtIsNil()).Only(ctx)
}
func (r *References) History(ctx context.Context, id uuid.UUID) (*ent.BookingHistory, error) {
	return r.client.BookingHistory.Query().Where(bookinghistory.IDEQ(id), bookinghistory.DeletedAtIsNil()).Only(ctx)
}
func (r *References) SeriesHasBookings(ctx context.Context, id uuid.UUID) (bool, error) {
	return r.client.Booking.Query().Where(booking.SeriesIDEQ(id), booking.DeletedAtIsNil()).Exist(ctx)
}
func (r *References) UserByEmail(ctx context.Context, email string) (*ent.User, error) {
	return r.client.User.Query().Where(user.EmailEQ(email), user.DeletedAtIsNil()).Only(ctx)
}
func (r *References) Register(ctx context.Context, name, email, hash string) (*ent.User, error) {
	return r.client.User.Create().SetFullName(name).SetEmail(email).SetPasswordHash(hash).SetRole(user.RoleUSER).Save(ctx)
}
func (r *References) CreateAdmin(ctx context.Context, name, email, hash string) (*ent.User, error) {
	return r.client.User.Create().SetFullName(name).SetEmail(email).SetPasswordHash(hash).SetRole(user.RoleADMIN).Save(ctx)
}
