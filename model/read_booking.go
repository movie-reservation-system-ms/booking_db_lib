package model

/*
|--------------------------------------------------------------------------
| Get Bookings
|--------------------------------------------------------------------------
*/

// Request for fetching all bookings
type GetBookingsRequest struct {
	// User identifier
	UserID *string `json:"user_id,omitempty"`

	// Pagination limit
	Limit uint32 `json:"limit"`

	// Pagination offset
	Offset uint32 `json:"offset"`
}

// Response containing booking list
type GetBookingsResponse struct {
	// List of bookings
	Bookings []Booking `json:"bookings"`

	// Total available records
	Total uint64 `json:"total"`
}

/*
|--------------------------------------------------------------------------
| Get Booking By ID
|--------------------------------------------------------------------------
*/

// Request for fetching a single booking
type GetBookingByIdRequest struct {
	// Booking identifier
	BookingID string `json:"booking_id"`

	// User identifier
	UserID *string `json:"user_id,omitempty"`
}

// Response containing booking details
type GetBookingByIdResponse struct {
	// Booking entity
	Booking Booking `json:"booking"`
}
