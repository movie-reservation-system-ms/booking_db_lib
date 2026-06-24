package model

/*
|--------------------------------------------------------------------------
| Booking Status
|--------------------------------------------------------------------------
*/

type BookingStatus int32

const (
	BookingStatusUnspecified BookingStatus = 0
	BookingStatusPending     BookingStatus = 1
	BookingStatusConfirmed   BookingStatus = 2
	BookingStatusCancelled   BookingStatus = 3
	BookingStatusFailed      BookingStatus = 4
)

/*
|--------------------------------------------------------------------------
| Booking
|--------------------------------------------------------------------------
*/

type Booking struct {
	// Unique booking identifier
	BookingID string `json:"booking_id"`

	// User identifier
	UserID string `json:"user_id"`

	// Movie identifier
	MovieID string `json:"movie_id"`

	// Theatre identifier
	TheatreID string `json:"theatre_id"`

	// Show schedule identifier
	ScheduleID string `json:"schedule_id"`

	// Reserved seats
	SeatIDs []string `json:"seat_ids"`

	// Total ticket count
	TicketCount uint32 `json:"ticket_count"`

	// Total booking amount
	TotalAmount float64 `json:"total_amount"`

	// Current booking status
	Status BookingStatus `json:"status"`

	// Cancel booking reason
	Reason *string `json:"reason,omitempty"`

	// Booking creation timestamp (Unix timestamp)
	CreatedAt int64 `json:"created_at"`

	// Last update timestamp (Unix timestamp)
	UpdatedAt int64 `json:"updated_at"`
}
