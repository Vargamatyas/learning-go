package channelmultiplexer

import (
	"context"
	"reflect"
)

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

func ChannelMultiplex(ctx context.Context, inputs []chan any) chan any {
	out := make(chan any)
	cases := []reflect.SelectCase{
		{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(ctx.Done())},
		{Dir: reflect.SelectSend},
	}
	for _, input := range inputs {
		if input != nil {
			cases = append(cases, reflect.SelectCase{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(input)})
		}
	}

	go func() {
		defer close(out)
		var pending []reflect.Value
		for len(cases) > 2 || len(pending) > 0 {
			if ctx.Err() != nil {
				return
			}

			// A zero channel disables the send case until a value is queued.
			// The receive cases stay active while no one reads the output.
			cases[1].Chan = reflect.Value{}
			cases[1].Send = reflect.Value{}
			if len(pending) > 0 {
				cases[1].Chan = reflect.ValueOf(out)
				cases[1].Send = pending[0]
			}

			chosen, value, ok := reflect.Select(cases)
			switch {
			case chosen == 0:
				return
			case chosen == 1:
				pending[0] = reflect.Value{}
				pending = pending[1:]
			case ok:
				pending = append(pending, value)
			default:
				cases[chosen] = cases[len(cases)-1]
				cases = cases[:len(cases)-1]
			}
		}
	}()
	return out
}

// The generated exercise tests use the unexported name from the README example.
func channelMultiplex(ctx context.Context, inputs []chan any) chan any {
	return ChannelMultiplex(ctx, inputs)
}
