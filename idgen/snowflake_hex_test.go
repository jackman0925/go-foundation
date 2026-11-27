package idgen

import (
	"strconv"
	"sync"
	"testing"
)

func TestSnowflakeNextHexSharesSequence(t *testing.T) {
	g, err := NewSnowflake(SnowflakeOptions{MachineID: 7})
	if err != nil {
		t.Fatal(err)
	}
	g.now = func() int64 { return g.epochMillis + 123456789 }
	first, err := g.NextID()
	if err != nil {
		t.Fatal(err)
	}
	text, err := g.NextHex()
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := strconv.ParseInt(text, 16, 64)
	if err != nil || decoded != first+1 {
		t.Fatalf("%q => %d, %v", text, decoded, err)
	}
	if text != strconv.FormatInt(first+1, 16) || len(text) > 16 {
		t.Fatalf("unexpected encoding %q", text)
	}
	last, err := g.NextID()
	if err != nil || last != first+2 {
		t.Fatalf("%d %v", last, err)
	}
}

func TestSnowflakeNextHexRollback(t *testing.T) {
	g, err := NewSnowflake(SnowflakeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	g.now = func() int64 { return g.epochMillis + 100 }
	if _, err := g.NextHex(); err != nil {
		t.Fatal(err)
	}
	g.now = func() int64 { return g.epochMillis + 99 }
	if text, err := g.NextHex(); err == nil || text != "" {
		t.Fatalf("%q %v", text, err)
	}
}

func TestSnowflakeNextHexConcurrentMixedCalls(t *testing.T) {
	g, err := NewSnowflake(SnowflakeOptions{MachineID: 1})
	if err != nil {
		t.Fatal(err)
	}
	g.now = func() int64 { return g.epochMillis + 1000 }
	const count = 200
	results := make(chan int64, count)
	var wg sync.WaitGroup
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(hex bool) {
			defer wg.Done()
			var id int64
			var err error
			if hex {
				var text string
				text, err = g.NextHex()
				if err == nil {
					id, err = strconv.ParseInt(text, 16, 64)
				}
			} else {
				id, err = g.NextID()
			}
			if err != nil {
				t.Error(err)
				return
			}
			results <- id
		}(i%2 == 0)
	}
	wg.Wait()
	close(results)
	seen := make(map[int64]bool)
	for id := range results {
		if seen[id] {
			t.Fatalf("duplicate %d", id)
		}
		seen[id] = true
	}
	if len(seen) != count {
		t.Fatalf("got %d ids", len(seen))
	}
}
