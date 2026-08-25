package cabin

import "errors"

func (c *Cabin) Load() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.load
}

func (c *Cabin) Capacity() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.capacity
}

func (c *Cabin) IsFull() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.load >= c.capacity
}

func (c *Cabin) Board(n int) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if n < 0 {
		return errors.New("negative board count")
	}
	if c.load+n > c.capacity {
		return errors.New("capacity exceeded")
	}
	c.load += n
	c.version++
	return nil
}

func (c *Cabin) Unload(n int) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if n < 0 || n > c.load {
		return errors.New("invalid unload count")
	}
	c.load -= n
	c.version++
	return nil
}

func (c *Cabin) LoadPercent() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.capacity <= 0 {
		return 0
	}
	return c.load * 100 / c.capacity
}
