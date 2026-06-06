package filter

import (
	"sync"

	"github.com/bits-and-blooms/bloom/v3"
)

// URLFilter is a probabilistic membership test for short codes.
// MightExist returning false is a hard guarantee the code does not exist.
// MightExist returning true means the code probably exists — still verify via cache/DB.
type URLFilter interface {
	Add(shortCode string)
	MightExist(shortCode string) bool
}

type bloomFilter struct {
	mu sync.RWMutex
	bf *bloom.BloomFilter
}

// NewBloomFilter creates a Bloom filter sized for the expected number of URLs
// and the acceptable false-positive rate (e.g. 0.01 = 1%).
func NewBloomFilter(capacity uint, falsePositiveRate float64) URLFilter {
	return &bloomFilter{
		bf: bloom.NewWithEstimates(capacity, falsePositiveRate),
	}
}

func (b *bloomFilter) Add(shortCode string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.bf.AddString(shortCode)
}

func (b *bloomFilter) MightExist(shortCode string) bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.bf.TestString(shortCode)
}
