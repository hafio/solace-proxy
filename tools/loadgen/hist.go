package main

import (
	"math"
	"math/bits"
	"sync/atomic"
	"time"
)

// The bucket rule: values are counted in whole microseconds. Below 16 us each
// microsecond is a bucket; from there on each power of two is cut into 16
// buckets of equal width, so a percentile is at most 1/16 above the true
// value. Values from 2^36 us (about 19 hours) on share the last bucket.
const (
	subBits  = 4
	subCount = 1 << subBits
	maxExp   = 36
	nBuckets = subCount + (maxExp-subBits)*subCount
)

const bucketRule = "whole microseconds; one bucket per microsecond below 16 us, then 16 buckets per power of two " +
	"up to 2^36 us; a percentile is the upper edge of its bucket, at most 1/16 above the true value, " +
	"and never above the maximum"

// histogram counts durations in a fixed number of buckets. It is safe for
// concurrent use and its size does not grow with the run.
type histogram struct {
	buckets [nBuckets]atomic.Uint64
	count   atomic.Uint64
	sum     atomic.Int64 // microseconds
	max     atomic.Int64
	min     atomic.Int64 // the minimum plus 1; 0 means none yet
}

// bucketOf returns the bucket of a value in microseconds.
func bucketOf(us uint64) int {
	if us < subCount {
		return int(us)
	}
	exp := bits.Len64(us) - 1
	if exp >= maxExp {
		return nBuckets - 1
	}
	sub := int(us>>(exp-subBits)) - subCount
	return subCount + (exp-subBits)*subCount + sub
}

// upperOf returns the largest value in microseconds of a bucket.
func upperOf(i int) uint64 {
	if i < subCount {
		return uint64(i)
	}
	shift := (i - subCount) / subCount
	sub := (i - subCount) % subCount
	return uint64(subCount+sub+1)<<shift - 1
}

func (h *histogram) observe(d time.Duration) {
	us := max(d.Microseconds(), 0)
	h.buckets[bucketOf(uint64(us))].Add(1)
	h.count.Add(1)
	h.sum.Add(us)
	for {
		cur := h.max.Load()
		if us <= cur || h.max.CompareAndSwap(cur, us) {
			break
		}
	}
	for {
		cur := h.min.Load()
		if (cur != 0 && us+1 >= cur) || h.min.CompareAndSwap(cur, us+1) {
			break
		}
	}
}

// latency is the summary of a histogram, in milliseconds.
type latency struct {
	Count uint64  `json:"count"`
	Min   float64 `json:"min_ms"`
	Mean  float64 `json:"mean_ms"`
	P50   float64 `json:"p50_ms"`
	P90   float64 `json:"p90_ms"`
	P99   float64 `json:"p99_ms"`
	P999  float64 `json:"p999_ms"`
	Max   float64 `json:"max_ms"`
}

func ms(us float64) float64 { return us / 1000 }

// quantile returns the value in microseconds below which the share q of the
// count observations lies.
func (h *histogram) quantile(q float64, count uint64) float64 {
	rank := uint64(math.Ceil(q * float64(count)))
	var seen uint64
	i := 0
	for ; i < nBuckets-1; i++ {
		seen += h.buckets[i].Load()
		if seen >= rank {
			break
		}
	}
	return float64(min(upperOf(i), uint64(h.max.Load())))
}

func (h *histogram) summary() latency {
	n := h.count.Load()
	if n == 0 {
		return latency{}
	}
	return latency{
		Count: n,
		Min:   ms(float64(h.min.Load() - 1)),
		Mean:  ms(float64(h.sum.Load()) / float64(n)),
		P50:   ms(h.quantile(0.5, n)),
		P90:   ms(h.quantile(0.9, n)),
		P99:   ms(h.quantile(0.99, n)),
		P999:  ms(h.quantile(0.999, n)),
		Max:   ms(float64(h.max.Load())),
	}
}
