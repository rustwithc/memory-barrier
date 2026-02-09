package barrier

import "sync"

type MemBarrier struct {
	max int
	count int
	lock *sync.Mutex
	cond *sync.Cond
}

func NewMemBarrier(max int) *MemBarrier {
	m := &MemBarrier{
		max: max,
		count: 0,
		lock: &sync.Mutex{},
	}
	m.cond = sync.NewCond(m.lock)
	return m
}

func MemoryBarrier(m *MemBarrier) {
	m.lock.Lock()
	m.count++
	
	if m.count == m.max {
		m.count = 0   // first make the counter zero for the next round
		m.cond.Broadcast()  // then wake up all the waiting goroutines
	} else {
		m.cond.Wait()
	}
	
	m.lock.Unlock()
}