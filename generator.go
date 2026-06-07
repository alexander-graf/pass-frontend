package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"math/big"
	"strings"

	xssh "golang.org/x/crypto/ssh"
)

// ── Alphabet helpers ──────────────────────────────────────

const (
	upper     = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	lower     = "abcdefghijklmnopqrstuvwxyz"
	digits    = "0123456789"
	symbols   = "!@#$%^&*()-_=+[]{}|;:,.<>?"
	ambiguous = "Il1O0"
)

func randBytes(n int) []byte {
	b := make([]byte, n)
	rand.Read(b)
	return b
}

func randChoice(charset string) byte {
	n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
	return charset[n.Int64()]
}

func shuffle(b []byte) {
	for i := len(b) - 1; i > 0; i-- {
		j, _ := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		b[i], b[j.Int64()] = b[j.Int64()], b[i]
	}
}

// ── Password ──────────────────────────────────────────────

func (a *App) GenPassword(length int, useUpper, useLower, useDigits, useSymbols, noAmbiguous bool) string {
	if length < 4 {
		length = 4
	}
	pool := ""
	if useUpper {
		pool += upper
	}
	if useLower {
		pool += lower
	}
	if useDigits {
		pool += digits
	}
	if useSymbols {
		pool += symbols
	}
	if pool == "" {
		pool = lower + digits
	}
	if noAmbiguous {
		filtered := ""
		for _, c := range pool {
			if !strings.ContainsRune(ambiguous, c) {
				filtered += string(c)
			}
		}
		pool = filtered
	}

	result := make([]byte, length)
	// Guarantee at least one char from each chosen set
	pos := 0
	sets := []struct {
		use bool
		set string
	}{
		{useUpper, upper}, {useLower, lower},
		{useDigits, digits}, {useSymbols, symbols},
	}
	for _, s := range sets {
		if s.use && pos < length {
			src := s.set
			if noAmbiguous {
				filtered := ""
				for _, c := range src {
					if !strings.ContainsRune(ambiguous, c) {
						filtered += string(c)
					}
				}
				src = filtered
			}
			if src != "" {
				result[pos] = randChoice(src)
				pos++
			}
		}
	}
	for i := pos; i < length; i++ {
		result[i] = randChoice(pool)
	}
	shuffle(result)
	return string(result)
}

// ── Passphrase ────────────────────────────────────────────

var wordList = strings.Fields(`ability above absent absorb abstract absurd abuse access accident account
accuse achieve acquire across action activity actor actual adapt address adapt
advance advice affair affect afford afraid again agency agent agree ahead
alarm album alert alive allow alone alter angel angle animal annual answer
appear apply approve army arrest arrive aspect assign assist assume attack
attend attract audit avoid award basic battle beach beauty become begin
behave believe below belong benefit betray birth blame blank blaze blend
bless block bloom board bonus boost border borrow bounce brave breach
bridge brief bright bring broad broke brown brush buddy budget build burst
buyer cabin canal cancel capital captain capture career carry casual cause
cease chain chair change charge charm chase cheap check choice choose claim
civil clear climb clock cloud coach coast color comic connect consider
control copper corner correct couple course crack crash crazy create crime
cross crush cycle daily dance danger daring debate decide defeat define
delay deliver deny derive design detect device digest direct divide dollar
doubt draft drain drama dream drink drive dwarf eager early earth eight
elect empty enemy engage enjoy entire equal error escape estate event exact
exist expand expect expert extend extra fabric factor false family fancy
fatal favor fiction final finish first fixed flame flash fleet float focus
force forest formal forge forward found frame fresh fruit fully future
gather gentle giant giant glide globe gloom glory graph grasp greet group
guard guest guide habit handle harsh heart heavy hence herald hidden honor
house human hurry ideal image imply index inner input insert into island
issue judge juice labor large laser later laugh layer learn leave legal
light limit linger local lodge logic loose lower lucky magic major manage
manor march match media merit metal might minor miracle model money month
moral mount music naive nerve never night noble noise north noted novel
nurse occur offer often order other outer owner paint panic paper party
patch pause pearl phase pilot pitch pixel place plain plane plant plasma
plate plaza plead pluck point polar power press price pride prime prior
prize probe proof proud pulse pupil quick quiet radio rapid reach ready
rebel recall reduce refer reform reign relay relax renew reply retire river
rough round royal ruler rural scale scene score scout seal sense serve
share shift shore sight since sixth skill slate sleep slide slope smart
smile solve spark spell split stand state stone store storm story stove
strip style swift sword table taste teach theme thick thing think throw
tight timer title toast total tough tower track trade train treat trial
trust truth twice ultra uncle under unite until upper urban valid value
vapor vault video vigor viral virus visit vital vocal voice voter watch
water weave whole width widow world worry worth woven yield young youth`)

func (a *App) GenPassphrase(wordCount int, sep string) string {
	if wordCount < 2 {
		wordCount = 2
	}
	if wordCount > 10 {
		wordCount = 10
	}
	words := make([]string, wordCount)
	n := big.NewInt(int64(len(wordList)))
	for i := range words {
		idx, _ := rand.Int(rand.Reader, n)
		words[i] = wordList[idx.Int64()]
	}
	return strings.Join(words, sep)
}

// ── API Key ───────────────────────────────────────────────

func (a *App) GenAPIKey(format, prefix string) string {
	var key string
	switch format {
	case "uuid":
		b := randBytes(16)
		b[6] = (b[6] & 0x0f) | 0x40
		b[8] = (b[8] & 0x3f) | 0x80
		key = fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
			b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
	case "hex":
		key = hex.EncodeToString(randBytes(32))
	case "base62":
		charset := upper + lower + digits
		b := randBytes(43)
		out := make([]byte, 43)
		for i, v := range b {
			out[i] = charset[int(v)%len(charset)]
		}
		key = string(out)
	default: // base64url
		key = base64.RawURLEncoding.EncodeToString(randBytes(32))
	}
	if prefix != "" {
		return prefix + "_" + key
	}
	return key
}

// ── AES Key ───────────────────────────────────────────────

func (a *App) GenAES(bits int) string {
	byteLen := bits / 8
	if byteLen < 16 {
		byteLen = 32
	}
	return hex.EncodeToString(randBytes(byteLen))
}

// ── JWT / Generic secret ──────────────────────────────────

func (a *App) GenSecret(bits int) string {
	return base64.RawURLEncoding.EncodeToString(randBytes(bits / 8))
}

// ── TOTP secret ───────────────────────────────────────────

func (a *App) GenTOTP() string {
	return base32.StdEncoding.WithPadding(base32.NoPadding).
		EncodeToString(randBytes(20))
}

// ── SSH keypair ───────────────────────────────────────────

type SSHKeyPair struct {
	PrivateKey  string `json:"privateKey"`
	PublicKey   string `json:"publicKey"`
	Fingerprint string `json:"fingerprint"`
	KeyType     string `json:"keyType"`
	Error       string `json:"error,omitempty"`
}

func (a *App) GenSSH(keyType string) SSHKeyPair {
	switch keyType {
	case "rsa4096":
		return genRSA(4096)
	case "rsa2048":
		return genRSA(2048)
	default:
		return genEd25519()
	}
}

func genEd25519() SSHKeyPair {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return SSHKeyPair{Error: err.Error()}
	}
	privBlock, err := xssh.MarshalPrivateKey(priv, "")
	if err != nil {
		return SSHKeyPair{Error: err.Error()}
	}
	sshPub, err := xssh.NewPublicKey(pub)
	if err != nil {
		return SSHKeyPair{Error: err.Error()}
	}
	return SSHKeyPair{
		KeyType:     "ed25519",
		PrivateKey:  string(pem.EncodeToMemory(privBlock)),
		PublicKey:   strings.TrimSpace(string(xssh.MarshalAuthorizedKey(sshPub))),
		Fingerprint: xssh.FingerprintSHA256(sshPub),
	}
}

func genRSA(bits int) SSHKeyPair {
	priv, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return SSHKeyPair{Error: err.Error()}
	}
	privBlock, err := xssh.MarshalPrivateKey(priv, "")
	if err != nil {
		return SSHKeyPair{Error: err.Error()}
	}
	sshPub, err := xssh.NewPublicKey(&priv.PublicKey)
	if err != nil {
		return SSHKeyPair{Error: err.Error()}
	}
	return SSHKeyPair{
		KeyType:     fmt.Sprintf("rsa%d", bits),
		PrivateKey:  string(pem.EncodeToMemory(privBlock)),
		PublicKey:   strings.TrimSpace(string(xssh.MarshalAuthorizedKey(sshPub))),
		Fingerprint: xssh.FingerprintSHA256(sshPub),
	}
}
