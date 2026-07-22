package error

import "errors"

var (
	ErrOrderNotFound        = errors.New("order not found")
	ErrFieldAlreadyBooked   = errors.New("field schedule is already booked")
	ErrOrderAlreadyExpired  = errors.New("order is already expired")
	ErrOrderAlreadyCanceled = errors.New("order is already canceled")
)

var OrderErrors = []error{
	ErrOrderNotFound,
	ErrFieldAlreadyBooked,
	ErrOrderAlreadyExpired,
	ErrOrderAlreadyCanceled,
}
