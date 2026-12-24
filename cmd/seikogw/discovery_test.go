package main

import "testing"

func TestNearbyInvitation(t *testing.T) {
	tempDB(t)
	a, b := new(Desktop), new(Desktop)
	for _, d := range []*Desktop{a, b} {
		if e := d.StartSharing("127.0.0.1"); e != nil {
			t.Fatal(e)
		}
		defer d.StopSharing()
	}
	invite, e := a.UsageInvitation()
	if e != nil || a.Devices().Advertised || b.VerifyNearby(invite, a.Devices().ServiceID) != nil || b.VerifyNearby(invite, b.Devices().ServiceID) == nil || b.VerifyNearby("", a.Devices().ServiceID) == nil {
		t.Fatal("incorrect discovery match")
	}
	stopped := 0
	a.devices.withdraw = func() { stopped++ }
	a.StopSharing()
	if stopped != 1 || a.Devices().Advertised {
		t.Fatal("publication leaked")
	}
}
