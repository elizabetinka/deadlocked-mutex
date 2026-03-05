package node

import (
	"github.com/nikitakosatka/hive/pkg/hive"
)

// MutexNode is a hive.Node that exposes a distributed mutual exclusion API.
type MutexNode interface {
	hive.Node

	// Lock blocks until the node enters the critical section.
	Lock() error

	// Unlock releases the critical section.
	Unlock() error

	// InCriticalSection reports whether this node currently holds the mutex.
	InCriticalSection() bool
}

// EventKind distinguishes between send and receive events.
type EventKind int

const (
	EventSend EventKind = iota
	EventReceive
)

// Event represents an application-level event used for building consistent cuts.
// For Chandy-Lamport style reasoning, we track send/receive of Maekawa
// REQUEST messages.
type Event struct {
	NodeID string
	Index  int

	Kind EventKind

	From string
	To   string

	MsgType   messageType
	Requester string
	Timestamp int
}

// messageType enumerates logical message types used by the Maekawa
// algorithm. They are carried inside hive.Message.Payload.
type messageType int

const (
	msgLock messageType = iota + 1
	msgOk
	msgUnlock
)

// MaekawaMutexNode implements MutexNode using Maekawa's quorum–based mutex.
type MaekawaMutexNode struct {
	*hive.BaseNode

	allNodeIDs []string
	quorum     map[string]struct{}
}

// NewMaekawaMutexNode creates a new node with a Maekawa quorum constructed
// from the full list of node IDs.
func NewMaekawaMutexNode(id string, allNodeIDs []string) MutexNode {
	panic("Not implemented")
}

// Lock requests the distributed mutex using Maekawa's algorithm. It blocks
// until this node has obtained all votes in its quorum.
func (n *MaekawaMutexNode) Lock() error {
	panic("Not implemented")
}

// Unlock releases the distributed mutex and returns votes to quorum members.
func (n *MaekawaMutexNode) Unlock() error {
	panic("Not implemented")
}

// InCriticalSection reports whether this node currently holds the mutex.
func (n *MaekawaMutexNode) InCriticalSection() bool {
	panic("Not implemented")
}

// Receive handles Maekawa protocol messages and snapshot markers.
func (n *MaekawaMutexNode) Receive(msg *hive.Message) error {
	panic("Not implemented")
}

// LocalState captures the event prefix of a node at some instant.
type LocalState struct {
	ID string

	// Events is the sequence of events recorded up to the snapshot cut.
	Events []Event
}

// GlobalState represents a consistent cut of the system at some instant.
type GlobalState struct {
	States map[string]LocalState
	// AllNodeIDs contains the IDs of all nodes participating in the snapshot.
	AllNodeIDs []string
}

// Snapshot initiates a Chandy-Lamport snapshot from the first node in the
// slice and waits until all nodes have completed the snapshot. It then
// collects the per-node event prefixes that form the cut.
func Snapshot(nodes []MutexNode) (GlobalState, error) {
	panic("Not implemented")
}

// HasDeadlock checks whether the wait-for graph constructed from this snapshot
// contains a cycle.
func (s GlobalState) HasDeadlock() bool {
	panic("Not implemented")
}

// IsConsistentCut checks a Chandy-Lamport style consistency property on this
// snapshot's events: for every receive event in the cut, there must exist a
// matching send event for the same message in the cut.
func (s GlobalState) IsConsistentCut() bool {
	panic("Not implemented")
}
