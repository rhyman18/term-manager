package access

import (
	"net/netip"
	"testing"
)

func TestSocketOwnerMatchesOnlyTheExactConnection(t *testing.T) {
	table := []byte(`  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode
   0: 0100007F:1E6E 00000000:0000 0A 00000000:00000000 00:00000000 00000000  1000        0 1 1 0000000000000000 100 0 0 10 0
   1: 0100007F:1E6E 0200007F:1E6E 01 00000000:00000000 00:00000000 00000000  1000        0 2 1 0000000000000000 20 4 30 10 -1
   2: 0100007F:D431 0100007F:1E6E 01 00000000:00000000 00:00000000 00000000  1000        0 3 1 0000000000000000 20 4 30 10 -1
   3: 0200007F:1E6E 0100007F:1E6E 01 00000000:00000000 00:00000000 00000000  1001        0 4 1 0000000000000000 20 4 30 10 -1
   4: 0200007F:D431 0100007F:1E6E 01 00000000:00000000 00:00000000 00000000  1001        0 5 1 0000000000000000 20 4 30 10 -1
`)
	server := procAddr(netip.MustParseAddrPort("127.0.0.1:7790"), false)
	for _, c := range []struct {
		client string
		uid    int
	}{
		{"127.0.0.1:54321", 1000},
		{"127.0.0.2:7790", 1001},
		{"127.0.0.2:54321", 1001},
	} {
		if uid, found := socketOwner(table, procAddr(netip.MustParseAddrPort(c.client), false), server); !found || uid != c.uid {
			t.Errorf("owner of %s = %d, %v; want %d", c.client, uid, found, c.uid)
		}
	}
	if _, found := socketOwner(table, procAddr(netip.MustParseAddrPort("127.0.0.1:54322"), false), server); found {
		t.Error("found a socket that is not in the table")
	}
	if uid, found := socketOwnerIn(table, server, "00000000:0000", "0A"); !found || uid != 1000 {
		t.Errorf("listener owner = %d, %v; want 1000", uid, found)
	}
}
