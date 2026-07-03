package agent

import (
	"sync"

	"github.com/zayeagle/omnidev-agent/internal/tools"
)

// filePersister queues async disk writes for a single agent (no SharedTaskContext).
type filePersister struct {
	wg          sync.WaitGroup
	pathLocks   map[string]*sync.Mutex
	pathLocksMu sync.Mutex
}

func newFilePersister() *filePersister {
	return &filePersister{pathLocks: make(map[string]*sync.Mutex)}
}

func (p *filePersister) pathLock(path string) *sync.Mutex {
	norm := normalizeToolPath(path)
	p.pathLocksMu.Lock()
	defer p.pathLocksMu.Unlock()
	if m, ok := p.pathLocks[norm]; ok {
		return m
	}
	m := &sync.Mutex{}
	p.pathLocks[norm] = m
	return m
}

func (p *filePersister) persistAsync(path string, content []byte, onFail func(error)) {
	if p == nil {
		return
	}
	p.wg.Add(1)
	go func() {
		defer p.wg.Done()
		lock := p.pathLock(path)
		lock.Lock()
		defer lock.Unlock()
		if err := tools.PersistFileBytes(path, content); err != nil && onFail != nil {
			onFail(err)
		}
	}()
}

func (p *filePersister) wait() {
	if p == nil {
		return
	}
	p.wg.Wait()
}
