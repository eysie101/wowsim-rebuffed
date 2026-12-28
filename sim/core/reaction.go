package core

import (
	"strconv"
	"time"
)

// ReactionDelay (station switch REACTION_MS, 0 by default): every rotation decision of a player is taken REACTION_MS
// after the moment it could first be taken (end of a GCD, end of a cast, a proc, a resource tick). By default the sim
// decides instantly, like a perfect bot. While nothing is castable the rotation still polls every 50 ms, so the average
// delay to react to something becoming ready while waiting is about REACTION_MS + 25 ms.
var ReactionDelay time.Duration

func loadReactionDelay() time.Duration {
	ms, err := strconv.Atoi(StationEnv("REACTION_MS"))
	if err != nil || ms <= 0 {
		return 0
	}
	return time.Duration(ms) * time.Millisecond
}

// delayDecision returns true when the decision was postponed (the caller must return).
func (apl *APLRotation) delayDecision(sim *Simulation) bool {
	delay := ReactionDelay
	if delay <= 0 {
		delay = apl.unit.RotationDelay
	}
	if delay <= 0 || apl.unit.Type != PlayerUnit || apl.reactionNow {
		return false
	}
	if apl.reactionAt > sim.CurrentTime {
		return true // already scheduled
	}
	if !apl.unit.GCD.IsReady(sim) || apl.unit.Hardcast.Expires > sim.CurrentTime {
		if apl.unit.gcdAction.consumed && !apl.unit.GCD.IsReady(sim) {
			apl.unit.SetGCDTimer(sim, apl.unit.GCD.ReadyAt())
		}
		return true
	}
	apl.reactionAt = sim.CurrentTime + delay
	sim.AddPendingAction(&PendingAction{
		NextActionAt: apl.reactionAt,
		OnAction: func(sim *Simulation) {
			apl.reactionNow = true
			apl.DoNextAction(sim)
			apl.reactionNow = false
		},
	})
	return true
}
