package catalog

import (
	"context"
	"sync"
)

// scanController permite un solo escaneo activo. Si cambian las carpetas,
// cancela la lectura y agrupa las peticiones pendientes en un reinicio.
type scanController struct {
	mu      sync.Mutex
	running bool
	again   bool
	stopNow context.CancelFunc
	closing bool
	wg      sync.WaitGroup
}

func (c *scanController) start(run func(context.Context) bool, onStopped func()) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.running || c.closing {
		return false
	}
	c.running, c.again = true, false
	ctx, cancel := context.WithCancel(context.Background())
	c.stopNow = cancel
	c.wg.Add(1)
	go c.loop(ctx, run, onStopped)
	return true
}

func (c *scanController) requestAgain(startIfIdle bool, run func(context.Context) bool, onStopped func()) {
	c.mu.Lock()
	if c.running {
		c.again = true
		c.stopNow()
		c.mu.Unlock()
		return
	}
	c.mu.Unlock()
	if startIfIdle && run != nil {
		c.start(run, onStopped)
	}
}

func (c *scanController) isBusy() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.running
}

func (c *scanController) stop() {
	c.mu.Lock()
	c.closing = true
	if c.stopNow != nil {
		c.stopNow()
	}
	c.mu.Unlock()
	c.wg.Wait()
}

func (c *scanController) loop(ctx context.Context, run func(context.Context) bool, onStopped func()) {
	defer c.wg.Done()
	for {
		completed := run(ctx)
		c.mu.Lock()
		c.stopNow()
		if !c.again || c.closing {
			c.running, c.stopNow, c.again = false, nil, false
			c.mu.Unlock()
			if !completed && onStopped != nil {
				onStopped()
			}
			return
		}
		c.again = false
		ctx, c.stopNow = context.WithCancel(context.Background())
		c.mu.Unlock()
	}
}
