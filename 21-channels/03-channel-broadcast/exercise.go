package channelbroadcaster

import "context"

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

func channelBroadcast(ctx context.Context, input <-chan any, outputs []chan<- any) {
	go func() {
		defer func() {
			for _, output := range outputs {
				close(output)
			}
		}()

		for {
			if ctx.Err() != nil {
				return
			}
			select {
			case <-ctx.Done():
				return
			case value, ok := <-input:
				if !ok {
					return
				}
				for _, output := range outputs {
					select {
					case <-ctx.Done():
						return
					case output <- value:
					default:
					}
				}
			}
		}
	}()
}
