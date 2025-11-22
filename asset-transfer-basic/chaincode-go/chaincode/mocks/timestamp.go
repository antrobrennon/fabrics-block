package mocks

import (
	"time"

	"github.com/hyperledger/fabric-protos-go-apiv2/peer"
)

func NewMockTimestamp() *peer.Timestamp {
	now := time.Now().UTC()
	return &peer.Timestamp{
		Seconds: now.Unix(),
		Nanos:   int32(now.Nanosecond()),
	}
}
