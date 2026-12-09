package dispatcher

import "context"

type Dispatcher interface {
	Dispatch(ctx context.Context) error
}
