// Package id generates prefixed random identifiers such as "geo_a1b2c3d4e5f6".
package id

import (
	"crypto/rand"
	"encoding/hex"
)

const (
	Geofence  = "geo"
	Vehicle   = "veh"
	Alert     = "alert"
	Violation = "viol"
	Event     = "evt"
)

func New(prefix string) string {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		panic(err) // crypto/rand failure is unrecoverable
	}
	return prefix + "_" + hex.EncodeToString(b)
}
