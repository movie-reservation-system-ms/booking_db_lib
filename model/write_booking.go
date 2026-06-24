package model

type CreateBookingRequest struct {
	Booking Booking `json:"booking"`
}

type CancelBooking struct {
	BookingID string  `json:"booking_id"`
	Reason    *string `json:"reason,omitempty"`
}
