package gin

import "testing"

// Made to fail on purpose: a run that fails keeps its machine, whose use the price is read from (4 Dec).
func TestPriceCheckFails(t *testing.T) { t.Fatal("made to fail for a price check") }
