package strategy

import (
	"gossip-protocol/config"
	"gossip-protocol/model"
	"log"
	"math/rand"
	"time"
)

// Local alias so we can use NodeState without the `model.` prefix.
type NodeState = model.NodeState

type AntiEntropyStrategy struct{}

type GossipStrategy interface {
	GenerateMessage(state map[string]*NodeState) model.GossipMessage
	Merge(local map[string]*NodeState, incoming model.GossipMessage) map[string]*NodeState
}

func (a *AntiEntropyStrategy) GenerateMessage(state map[string]*NodeState) model.GossipMessage {
	log.Printf("[STRATEGY] Anti-Entropy generating full state gossip: %v", state)
	return model.GossipMessage{
		SenderID:   config.SelfID,
		Timestamp:  time.Now(),
		NodeHealth: state,
		Config:     *config.CurrentConfig,
	}
}
func (a *AntiEntropyStrategy) Merge(_ map[string]*NodeState, incoming model.GossipMessage) map[string]*NodeState {
	return incoming.NodeHealth
}

type RumorMongeringStrategy struct{}

func (r *RumorMongeringStrategy) GenerateMessage(state map[string]*NodeState) model.GossipMessage {
	partial := map[string]*NodeState{}
	for k, v := range state {
		if rand.Intn(2) == 0 {
			partial[k] = v
		}
	}
	partial[config.SelfID.String()].Port = config.Port
	partial[config.SelfID.String()].Charge = rand.Intn(100) // Valeur aléatoire entre 0 et 99
	log.Printf("[STRATEGY] Rumor-Mongering generating partial gossip: %v", partial)
	return model.GossipMessage{
		SenderID:   config.SelfID,
		Timestamp:  time.Now(),
		NodeHealth: partial,
		Config:     *config.CurrentConfig,
	}
} // update le truc
func (r *RumorMongeringStrategy) Merge(local map[string]*NodeState, incoming model.GossipMessage) map[string]*NodeState {
	for k, v := range incoming.NodeHealth {
		local[k] = v
	}
	return local
}

type AggregationStrategy struct{}

func (a *AggregationStrategy) GenerateMessage(state map[string]*NodeState) model.GossipMessage {
	// Build a simple summary NodeState for "healthy" key. Other fields are left zero-valued.
	summary := map[string]*NodeState{"healthy": {Health: len(state) > 0}}
	log.Printf("[STRATEGY] Aggregation generating summary gossip: %v", summary)
	return model.GossipMessage{
		SenderID:   config.SelfID,
		Timestamp:  time.Now(),
		NodeHealth: summary,
		Config:     *config.CurrentConfig,
	}
}
func (a *AggregationStrategy) Merge(local map[string]*NodeState, incoming model.GossipMessage) map[string]*NodeState {
	return local
}

func GetGossipStrategy(name string) GossipStrategy {
	switch name {
	case "anti-entropy":
		return &AntiEntropyStrategy{}
	case "rumor-mongering":
		return &RumorMongeringStrategy{}
	case "aggregation":
		return &AggregationStrategy{}
	default:
		return &AntiEntropyStrategy{}
	}
}
