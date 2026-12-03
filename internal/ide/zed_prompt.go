package ide

import "net/url"

const agentURLPrefix = "zed://agent?prompt="

func draftURL(d Draft) string {
	return agentURLPrefix + url.QueryEscape(d.Prompt())
}
