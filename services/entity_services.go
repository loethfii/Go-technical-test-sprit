package services

import (
	"context"
	"strings"
	"time"
	_ "time/tzdata" // Keep IANA timezone validation available in the Alpine runtime image.

	"github.com/google/uuid"
	"user-management-go/dto"
	"user-management-go/ent"
	"user-management-go/repositories"
)

func relationError(err error, field string) error {
	if ent.IsNotFound(err) {
		return dto.BadRequest(field + " must reference an accessible, non-deleted record")
	}
	return err
}
func NewUserService(repo *repositories.Repository[*ent.User, *dto.UserInput]) *Resource[*ent.User, *dto.UserInput] {
	s := &Resource[*ent.User, *dto.UserInput]{Repo: repo, ScopeByOwner: true, AdminList: true, AdminCreate: true, AdminDelete: true}
	s.Prepare = func(ctx context.Context, in *dto.UserInput, current *ent.User, p dto.Principal, create bool) error {
		if in.Role.Set && !p.IsAdmin() {
			return dto.Forbidden()
		}
		if in.Email.Set {
			email, err := dto.NormalizeEmail(in.Email.Value)
			if err != nil {
				return dto.BadRequest(err.Error())
			}
			in.Email.Value = email
		}
		if in.FullName.Set {
			in.FullName.Value = strings.TrimSpace(in.FullName.Value)
		}
		if in.Password.Set {
			hash, err := HashPassword(in.Password.Value)
			if err != nil {
				return err
			}
			in.Password.Value = hash
		}
		return nil
	}
	return s
}
func NewRoomService(repo *repositories.Repository[*ent.Room, *dto.RoomInput]) *Resource[*ent.Room, *dto.RoomInput] {
	return &Resource[*ent.Room, *dto.RoomInput]{Repo: repo, AdminWrite: true}
}
func NewBookingSeriesService(repo *repositories.Repository[*ent.BookingSeries, *dto.BookingSeriesInput], refs *repositories.References) *Resource[*ent.BookingSeries, *dto.BookingSeriesInput] {
	s := &Resource[*ent.BookingSeries, *dto.BookingSeriesInput]{Repo: repo, ScopeByOwner: true}
	s.Prepare = func(ctx context.Context, in *dto.BookingSeriesInput, current *ent.BookingSeries, p dto.Principal, create bool) error {
		owner, roomID := in.UserID.Value, in.RoomID.Value
		zone := in.Timezone.Value
		if !create {
			if !in.UserID.Set {
				owner = current.UserID
			}
			if !in.RoomID.Set {
				roomID = current.RoomID
			}
			if !in.Timezone.Set {
				zone = current.Timezone
			}
		}
		if !p.IsAdmin() && owner != p.ID {
			return dto.Forbidden()
		}
		if _, err := refs.User(ctx, owner); err != nil {
			return relationError(err, "user_id")
		}
		if _, err := refs.Room(ctx, roomID); err != nil {
			return relationError(err, "room_id")
		}
		if zone != "" {
			if _, err := time.LoadLocation(zone); err != nil {
				return dto.BadRequest("timezone must be a valid IANA timezone")
			}
		}
		return nil
	}
	s.BeforeDelete = func(ctx context.Context, current *ent.BookingSeries) error {
		exists, err := refs.SeriesHasBookings(ctx, current.ID)
		if err != nil {
			return err
		}
		if exists {
			return dto.Conflict("Delete the series occurrences first; cancelling a series preserves its occurrences")
		}
		return nil
	}
	return s
}
func NewBookingService(repo *repositories.Repository[*ent.Booking, *dto.BookingInput], refs *repositories.References) *Resource[*ent.Booking, *dto.BookingInput] {
	s := &Resource[*ent.Booking, *dto.BookingInput]{Repo: repo, ScopeByOwner: true}
	s.Prepare = func(ctx context.Context, in *dto.BookingInput, current *ent.Booking, p dto.Principal, create bool) error {
		owner, roomID := in.UserID.Value, in.RoomID.Value
		start, end, deadline := in.StartsAt.Value, in.EndsAt.Value, in.CheckInDeadlineAt.Value
		var series *uuid.UUID
		var original *time.Time
		if !create {
			if !in.UserID.Set {
				owner = current.UserID
			}
			if !in.RoomID.Set {
				roomID = current.RoomID
			}
			if !in.StartsAt.Set {
				start = current.StartsAt
			}
			if !in.EndsAt.Set {
				end = current.EndsAt
			}
			if !in.CheckInDeadlineAt.Set {
				deadline = current.CheckInDeadlineAt
			}
			series = current.SeriesID
			original = current.OriginalStartsAt
		}
		if in.SeriesID.Set {
			series = nil
			if !in.SeriesID.Null {
				series = &in.SeriesID.Value
			}
		}
		if in.OriginalStartsAt.Set {
			original = nil
			if !in.OriginalStartsAt.Null {
				original = &in.OriginalStartsAt.Value
			}
		}
		if !p.IsAdmin() && owner != p.ID {
			return dto.Forbidden()
		}
		if !end.After(start) {
			return dto.BadRequest("ends_at must be later than starts_at")
		}
		if deadline.Before(start) || !deadline.Before(end) {
			return dto.BadRequest("check_in_deadline_at must be within [starts_at, ends_at)")
		}
		if (series == nil) != (original == nil) {
			return dto.BadRequest("series_id and original_starts_at must both be set or both be null")
		}
		if _, err := refs.User(ctx, owner); err != nil {
			return relationError(err, "user_id")
		}
		if _, err := refs.Room(ctx, roomID); err != nil {
			return relationError(err, "room_id")
		}
		if series != nil {
			parent, err := refs.Series(ctx, *series)
			if err != nil {
				return relationError(err, "series_id")
			}
			if parent.UserID != owner {
				return dto.BadRequest("series_id must belong to the booking owner")
			}
		}
		return nil
	}
	return s
}
func NewBookingHistoryService(repo *repositories.Repository[*ent.BookingHistory, *dto.BookingHistoryInput], refs *repositories.References) *Resource[*ent.BookingHistory, *dto.BookingHistoryInput] {
	s := &Resource[*ent.BookingHistory, *dto.BookingHistoryInput]{Repo: repo, ScopeByOwner: true, AdminWrite: true}
	s.Prepare = func(ctx context.Context, in *dto.BookingHistoryInput, current *ent.BookingHistory, p dto.Principal, create bool) error {
		id := in.BookingID.Value
		if !create && !in.BookingID.Set {
			id = current.BookingID
		}
		if _, err := refs.Booking(ctx, id); err != nil {
			return relationError(err, "booking_id")
		}
		if in.ActorUserID.Set && !in.ActorUserID.Null {
			if _, err := refs.User(ctx, in.ActorUserID.Value); err != nil {
				return relationError(err, "actor_user_id")
			}
		}
		return nil
	}
	return s
}
func NewNotificationService(repo *repositories.Repository[*ent.Notification, *dto.NotificationInput], refs *repositories.References) *Resource[*ent.Notification, *dto.NotificationInput] {
	s := &Resource[*ent.Notification, *dto.NotificationInput]{Repo: repo, ScopeByOwner: true, AdminWrite: true}
	s.Prepare = func(ctx context.Context, in *dto.NotificationInput, current *ent.Notification, p dto.Principal, create bool) error {
		bookingID, historyID, recipientID := in.BookingID.Value, in.BookingHistoryID.Value, in.RecipientUserID.Value
		if !create {
			if !in.BookingID.Set {
				bookingID = current.BookingID
			}
			if !in.BookingHistoryID.Set {
				historyID = current.BookingHistoryID
			}
			if !in.RecipientUserID.Set {
				recipientID = current.RecipientUserID
			}
		}
		if _, err := refs.Booking(ctx, bookingID); err != nil {
			return relationError(err, "booking_id")
		}
		history, err := refs.History(ctx, historyID)
		if err != nil {
			return relationError(err, "booking_history_id")
		}
		if history.BookingID != bookingID {
			return dto.BadRequest("booking_history_id must belong to booking_id")
		}
		if _, err := refs.User(ctx, recipientID); err != nil {
			return relationError(err, "recipient_user_id")
		}
		if in.RecipientAddress.Set {
			email, err := dto.NormalizeEmail(in.RecipientAddress.Value)
			if err != nil {
				return dto.BadRequest("recipient_address must be a valid email")
			}
			in.RecipientAddress.Value = email
		}
		return nil
	}
	return s
}
