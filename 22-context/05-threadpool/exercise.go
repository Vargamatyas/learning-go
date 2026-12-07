package threadpool

import (
	"context"
	"fmt"
	"sync"
)

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

type Runnable interface {
	Run(context.Context) error
}

type ThreadPool interface {
	Run(Runnable)
	Close()
}

type threadPool struct {
	ctx    context.Context
	cancel context.CancelFunc
	errors chan error

	ready     *sync.Cond
	tasks     []Runnable
	workers   sync.WaitGroup
	closeOnce sync.Once
}

func NewThreadPool(n int) (ThreadPool, chan error) {
	ctx, cancel := context.WithCancel(context.Background())
	pool := &threadPool{
		ctx:    ctx,
		cancel: cancel,
		errors: make(chan error, n),
		ready:  sync.NewCond(&sync.Mutex{}),
	}

	pool.workers.Add(n)
	for i := 0; i < n; i++ {
		go pool.work()
	}
	return pool, pool.errors
}

func (p *threadPool) Run(task Runnable) {
	p.ready.L.Lock()
	defer p.ready.L.Unlock()

	if p.ctx.Err() == nil {
		p.tasks = append(p.tasks, task)
		p.ready.Signal()
	}
}

func (p *threadPool) Close() {
	p.closeOnce.Do(func() {
		p.ready.L.Lock()
		p.cancel()
		p.tasks = nil
		p.ready.Broadcast()
		p.ready.L.Unlock()

		p.workers.Wait()
		close(p.errors)
	})
}

func (p *threadPool) work() {
	defer p.workers.Done()
	for {
		p.ready.L.Lock()
		for len(p.tasks) == 0 && p.ctx.Err() == nil {
			p.ready.Wait()
		}
		if p.ctx.Err() != nil {
			p.ready.L.Unlock()
			return
		}

		// Take the next task under the queue lock, then release it before running user code.
		task := p.tasks[0]
		p.tasks[0] = nil
		p.tasks = p.tasks[1:]
		p.ready.L.Unlock()

		if err := task.Run(p.ctx); err != nil {
			select {
			case p.errors <- err:
			default:
				fmt.Println(err)
			}
		}
	}
}
