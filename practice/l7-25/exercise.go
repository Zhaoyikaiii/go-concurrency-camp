// L7-25 Raft 的选举与复制
package exercise

type Voter struct{}

func NewVoter(term, lastLogTerm, lastLogIndex int) *Voter {
	panic("TODO: NewVoter")
}

func (v *Voter) RequestVote(term int, candidate string, lastLogTerm, lastLogIndex int) bool {
	panic("TODO: RequestVote")
}

func (v *Voter) Term() int {
	panic("TODO: Term")
}
