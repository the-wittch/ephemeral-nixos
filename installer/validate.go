package main

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The rules are the config's, from the contract; only what to say when an answer breaks one is
// the installer's.

func checkHostname(s string) error {
	if !rules.allows("hostname", s) {
		return fmt.Errorf("letters, digits, _ and hyphens, starting and ending with a letter or digit, such as my-laptop")
	}
	return nil
}

func checkUsername(s string) error {
	if !rules.allows("username", s) {
		return fmt.Errorf("lowercase letters, digits, _ and -, starting with a letter or _, up to 32")
	}
	return nil
}

func checkSwap(s string) error {
	if !rules.allows("swapSize", s) {
		return fmt.Errorf("a size such as 4G or 8192M")
	}
	return nil
}

// The config takes a size in bytes too, but typed here, 0 or 16 is a mistake: install.sh wants 64M.
func checkSwapSize(s string) error {
	if strings.Trim(s, "0123456789") == "" || strings.Trim(s, "0KMGT") == "" {
		return fmt.Errorf("a size with its unit, such as 4G or 8192M")
	}
	return checkSwap(s)
}

func checkTimezone(s string) error {
	if !rules.allows("timeZone", s) {
		return fmt.Errorf("a zone such as Europe/Berlin")
	}
	return nil
}

func checkLayout(s string) error {
	if !rules.allows("keyboardLayout", s) {
		return fmt.Errorf("a layout code such as us, de or us,de")
	}
	return nil
}

func checkVariant(s string) error {
	if !rules.allows("keyboardVariant", s) {
		return fmt.Errorf("a variant code such as nodeadkeys, or nothing")
	}
	return nil
}

func checkLocale(s string) error {
	if !rules.allows("locale", s) {
		return fmt.Errorf("a language such as en_US.UTF-8")
	}
	return nil
}

func checkVault(s string) error {
	if !rules.allows("passSshVault", s) {
		return fmt.Errorf("a vault name without quotes, $, backticks or backslashes")
	}
	return nil
}

// empty is for every agent but custom, so the field that asks for it takes that as a mistake
func checkSocket(s string) error {
	if !rules.allows("sshAgentSocket", s) {
		return fmt.Errorf("a path starting with / or ~/, such as ~/.ssh/agent.sock")
	}
	return nil
}

func checkSSHAgent(s string) error {
	if !rules.allows("sshAgent", s) {
		return fmt.Errorf("one of %s", strings.Join(rules.values["sshAgent"], ", "))
	}
	return nil
}

func agentChoices() []choice { return rules.menus["sshAgent"] }

func checkControlD(s string) error {
	if !rules.allows("controldResolver", s) {
		return fmt.Errorf("the resolver id from the Control D dashboard, such as abcd1234")
	}
	return nil
}

func checkSSHKey(s string) error {
	if !rules.allows("sshKeys", s) {
		return fmt.Errorf("a public key, such as ssh-ed25519 AAAA… you@laptop, and not the private one")
	}
	return nil
}

// GitHub's own rule for user names, checked before the name goes into a URL
var githubNameRe = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9-]{0,37}[A-Za-z0-9])?$`)

func checkGitHubName(s string) error {
	if !githubNameRe.MatchString(s) {
		return fmt.Errorf("a GitHub user name, such as github:octocat")
	}
	return nil
}

func checkDesktop(s string) error {
	if !rules.allows("desktop", s) {
		return fmt.Errorf("one of %s", strings.Join(rules.values["desktop"], ", "))
	}
	return nil
}

func checkNvidia(s string) error {
	if !rules.allows("nvidia", s) {
		return fmt.Errorf("one of %s", strings.Join(rules.values["nvidia"], ", "))
	}
	return nil
}

func checkProfile(s string) error {
	if !rules.allows("profile", s) {
		return fmt.Errorf("one of %s", strings.Join(rules.values["profile"], ", "))
	}
	return nil
}

// The login check and mkpasswd take 511 bytes, and the prompt at boot 512.
const maxSecret = 511

var errSecretTooLong = fmt.Errorf("too long, over %d bytes", maxSecret)

// disko reads them a line at a time, so a newline would split one in two
func checkPassphrase(s, again string) error {
	switch {
	case len(s) < 8:
		return fmt.Errorf("at least 8 characters")
	case len(s) > maxSecret:
		return errSecretTooLong
	case strings.IndexFunc(s, isControl) >= 0:
		return fmt.Errorf("no newlines, tabs or other control characters")
	case again != "" && s != again:
		return fmt.Errorf("the two don't match")
	}
	return nil
}

func checkPassword(s, again string) error {
	switch {
	case s == "":
		return fmt.Errorf("can't be empty")
	case len(s) > maxSecret:
		return errSecretTooLong
	case strings.IndexFunc(s, isControl) >= 0:
		return fmt.Errorf("no newlines, tabs or other control characters")
	case again != "" && s != again:
		return fmt.Errorf("the two don't match")
	}
	return nil
}

func isControl(r rune) bool { return r < 0x20 || r == 0x7f }

// the DNS menu, in the order the options screen shows it
func dnsChoices() []choice { return rules.menus["encryptedDns"] }

func checkDNS(s string) error {
	if !rules.allows("encryptedDns", s) {
		return fmt.Errorf("one of %s", strings.Join(rules.values["encryptedDns"], ", "))
	}
	return nil
}

func checkCustomDNS(s string) error {
	servers := strings.Fields(s)
	if len(servers) == 0 {
		return fmt.Errorf("at least one server, as address#name")
	}
	for _, sv := range servers {
		if !rules.allows("customDns", sv) {
			return fmt.Errorf("%s isn't address#name, such as 194.242.2.2#dns.mullvad.net", sv)
		}
	}
	return nil
}

// the words a guesser tries first, before anything clever; with digits and symbols taken off
var commonPasswords = map[string]bool{
	"password": true, "passwort": true, "motdepasse": true, "contraseña": true, "qwerty": true,
	"qwertyuiop": true, "azerty": true, "qwertz": true, "letmein": true, "welcome": true,
	"iloveyou": true, "admin": true, "administrator": true, "login": true, "secret": true,
	"dragon": true, "monkey": true, "sunshine": true, "princess": true, "football": true,
	"baseball": true, "superman": true, "batman": true, "master": true, "shadow": true,
	"trustno": true, "abc": true, "abcdef": true, "changeme": true, "default": true,
	"linux": true, "nixos": true, "ubuntu": true, "root": true, "toor": true, "user": true,
	"ephemeral": true, "computer": true, "laptop": true, "encryption": true, "luks": true,
}

// why a passphrase that's allowed is still easy to guess, or "" when it isn't; it only warns, since
// the disk's key derivation makes each guess slow and the choice is the user's
func weakPassphrase(s string) string {
	core := strings.ToLower(strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) {
			return r
		}
		return -1
	}, s))
	switch {
	case s == "":
		return ""
	case core == "" || commonPasswords[core] || len(uniqueRunes(s)) <= 3:
		return "this is among the first a guesser tries"
	case utf8.RuneCountInString(s) < 12:
		return "short ones are guessed sooner; 12 characters or more is safer"
	}
	return ""
}

func uniqueRunes(s string) map[rune]bool {
	seen := map[rune]bool{}
	for _, r := range s {
		seen[r] = true
	}
	return seen
}
