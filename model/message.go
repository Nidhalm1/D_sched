package model

import (
	"gossip-protocol/config"
	"time"

	"github.com/google/uuid"
)

type NodeState struct {
	Health     bool
	Charge     int
	Port       string
	LastUpdate time.Time
}

type GossipMessage struct {
	SenderID   uuid.UUID             `json:"senderId"`
	Timestamp  time.Time             `json:"timestamp"`
	NodeHealth map[string]*NodeState `json:"nodeHealth"`
	Config     config.GossipConfig   `json:"config"`
}
