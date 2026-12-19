//go:build !linux

package passphrase

func hasAgentAncestor() bool {
	return false
}
