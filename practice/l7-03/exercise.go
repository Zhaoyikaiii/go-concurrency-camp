// L7-03 聊天室的成员与昵称
package exercise

type Chat struct{}

func (c *Chat) Join(nick string) ([]string, bool) {
	panic("TODO: Join")
}

func (c *Chat) Say(nick, text string) (string, bool) {
	panic("TODO: Say")
}

func (c *Chat) Leave(nick string) {
	panic("TODO: Leave")
}

func (c *Chat) Roster() []string {
	panic("TODO: Roster")
}
