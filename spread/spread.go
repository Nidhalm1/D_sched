package spread

import (
	"bytes"
	"encoding/json"
	"gossip-protocol/controller"
	"gossip-protocol/model"
	"io"
	"log"
	"net/http"
)

type SpreadStrategy interface {
	Spread(msg model.GossipMessage, peers []string)
}
type NodeState = model.NodeState
type PushSpreadStrategy struct{}

func (p *PushSpreadStrategy) Spread(msg model.GossipMessage, peers []string) {
	for _, peer := range peers {
		go func(url string) {
			payload, _ := json.Marshal(msg)
			log.Printf("[SEND] Sending gossip → %s | Payload: %s", url, string(payload))

			resp, err := http.Post(url+"/gossip", "application/json", bytes.NewBuffer(payload)) // le type est application/json
			if err != nil {
				log.Printf("[ERROR] Failed to send gossip to %s: %v", url, err)
				return
			}
			defer resp.Body.Close()                                 //on ferme la connexion une fois fini
			log.Printf("[ACK] Gossip sent successfully to %s", url) // on fait rien avec la rep
		}(peer)
	}
}

type PullSpreadStrategy struct{}

func (p *PullSpreadStrategy) Spread(_ model.GossipMessage, peers []string) {
	for _, peer := range peers {
		go func(url string) {
			resp, err := http.Get(url + "/health")
			if err != nil {
				log.Printf("[ERROR] Failed to pull gossip ", url, err)
				return
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(resp.Body) // on lit l'etat body
			var state map[string]*NodeState
			if err := json.Unmarshal(body, &state); err == nil {
				controller.UpdateNodeHealth(state)
			} else {
				log.Printf("[ERROR] Failed to update from %s: %v", url, err)
			}
			log.Printf("[PULL] Pulled gossip from %s → %s", url, string(body))
		}(peer)
	}
}

type PushPullSpreadStrategy struct{}

func (p *PushPullSpreadStrategy) Spread(msg model.GossipMessage, peers []string) {
	(&PushSpreadStrategy{}).Spread(msg, peers)
	(&PullSpreadStrategy{}).Spread(msg, peers)
}

func GetSpreadStrategy(name string) SpreadStrategy {
	switch name {
	case "push":
		return &PushSpreadStrategy{}
	case "pull":
		return &PullSpreadStrategy{}
	case "push-pull":
		return &PushPullSpreadStrategy{}
	default:
		return &PushSpreadStrategy{}
	}
}
