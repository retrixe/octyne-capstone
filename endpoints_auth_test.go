package main

import (
	"testing"
	"time"

	"github.com/puzpuzpuz/xsync/v3"
)

func TestTicketAcceptedOnce(t *testing.T) {
	connector := &Connector{Tickets: xsync.NewMapOf[string, Ticket]()}
	ticket := "abc"
	connector.Tickets.Store(ticket, Ticket{Time: time.Now().Unix(), User: "u", Token: "tok", IPAddr: "127.0.0.1"})
	if _, ok := connector.Tickets.LoadAndDelete(ticket); !ok {
		t.Fatal("expected ticket to exist")
	}
	if _, ok := connector.Tickets.LoadAndDelete(ticket); ok {
		t.Fatal("ticket must not be accepted a second time")
	}
}