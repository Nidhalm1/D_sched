package controller

import (
	"gossip-protocol/config"
	"gossip-protocol/model"
	"log"
	"math/rand"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
)

type NodeState = model.NodeState

var (
	nodeHealth   = map[string]*NodeState{}
	nodeHealthMu sync.RWMutex
	configLock   sync.RWMutex
)

func StartHTTPServer() {
	r := gin.Default() // cree le serveur http pour recevoir les get et post

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) { // une fonction qui prend un pointeur  quand on recois /health on renvoie getnode et ok
		c.JSON(http.StatusOK, GetNodeHealth()) // on retourn seuelemtn les i ( bufferzinz) premiere de NodeHealth
	})

	// Gossip message receiver
	r.POST("/gossip", func(c *gin.Context) {
		var msg model.GossipMessage
		if err := c.ShouldBindJSON(&msg); err != nil { // rempler var mssg par le json recu
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		log.Printf("[RECV] Gossip received from %s | Health: %v", msg.SenderID, msg.NodeHealth)
		UpdateNodeHealth(msg.NodeHealth)
		UpdateConfigIfNewer(msg.Config)
		nodeHealth[msg.SenderID.String()].Health = true // car formcemnt celui qui m'envoie
		log.Printf("[STATE] Node health updated: %v", nodeHealth)

		c.JSON(http.StatusOK, gin.H{"status": "received"}) // celui qui la recois elle est traité ou ?
	})

	// Peer join endpoint
	r.POST("/join", func(c *gin.Context) { // recois {"url": "http://localhost:8080"} par exemple
		var peer struct {
			URL string `json:"url"` // URL vaut "http://localhost:8080" par exemple
		}
		if err := c.BindJSON(&peer); err != nil { // gere erreru automotique
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		configLock.Lock()
		config.Peers = append(config.Peers, peer.URL)
		configLock.Unlock()

		log.Printf("[JOIN] Peer added: %s | Current peers: %v", peer.URL, config.Peers)
		c.JSON(http.StatusOK, gin.H{"message": "Peer added"})
	})

	log.Printf("[HTTP] Listening on :%s", config.Port)
	r.Run(":" + config.Port) // demarre le serveur sur ce port
}

func GetNodeHealth() map[string]*NodeState {
	nodeHealthMu.RLock()         // prendre le verrou au debut
	defer nodeHealthMu.RUnlock() // le relacher à la fin de lecture

	copy := make(map[string]*NodeState)
	i := 0
	for k, v := range nodeHealth {
		copy[k] = v
		i++
		if i >= config.CurrentConfig.BufferSize {
			break
		}
	}
	return copy
}

func UpdateNodeHealth(newHealth map[string]*NodeState) { // car là on envoie tt la list emais si on envoie autre chose ca marhce pas
	nodeHealthMu.Lock()
	defer nodeHealthMu.Unlock()
	for k, v := range newHealth {
		if _, exists := nodeHealth[k]; !exists { // si existe deja
			nodeHealth[k] = v
		} else {
			nodeHealth[k].Charge = v.Charge
			nodeHealth[k].Health = v.Health
			nodeHealth[k].Port = v.Port
			nodeHealth[k].LastUpdate = v.LastUpdate
		}
	}
}
func UpdateConfigIfNewer(cfg config.GossipConfig) {
	configLock.Lock()
	defer configLock.Unlock()

	config.CurrentConfig.Fanout = cfg.Fanout
	config.CurrentConfig.Interval = cfg.Interval
	config.CurrentConfig.BufferSize = cfg.BufferSize

	log.Printf("[CONFIG] Updated local config: %+v", config.CurrentConfig)
}

func GetRandomPeers(n int) []string {
	configLock.RLock()
	defer configLock.RUnlock()

	if len(config.Peers) == 0 {
		return []string{}
	}

	selected := make([]string, 0, n)
	perm := rand.Perm(len(config.Peers))
	for i := 0; i < n && i < len(config.Peers); i++ {
		selected = append(selected, config.Peers[perm[i]])
	}
	return selected
}
