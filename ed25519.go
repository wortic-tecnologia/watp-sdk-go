package watp

import (
	"crypto/ed25519"
	"encoding/hex"
	"fmt"
	"strings"
)

// Ed25519 por nó (evolução do HMAC legado). A mensagem assinada amarra o remetente ao hash:
// "WATP-ED25519-V1\n" + remetente + "\n" + hash. É o mesmo formato do recibo do nó em https://watp.wortic.com/api/v1/node.
const ed25519Prefixo = "ed25519="

func Ed25519Mensagem(remetente string, hash string) []byte {
	return []byte("WATP-ED25519-V1\n" + remetente + "\n" + hash)
}

// SignNodeEd25519 assina com a semente de 32 bytes do nó e devolve "ed25519=" + 128 hex.
func SignNodeEd25519(semente []byte, remetente string, hash string) (string, error) {
	if len(semente) != ed25519.SeedSize {
		return "", fmt.Errorf("a semente Ed25519 tem 32 bytes")
	}
	chave := ed25519.NewKeyFromSeed(semente)
	return ed25519Prefixo + hex.EncodeToString(ed25519.Sign(chave, Ed25519Mensagem(remetente, hash))), nil
}

// VerifyNodeEd25519 confere a assinatura com a chave pública do nó. Falso para qualquer forma errada.
func VerifyNodeEd25519(pub []byte, remetente string, hash string, assinatura string) bool {
	if len(pub) != ed25519.PublicKeySize || !strings.HasPrefix(assinatura, ed25519Prefixo) {
		return false
	}
	sig, err := hex.DecodeString(strings.TrimPrefix(assinatura, ed25519Prefixo))
	if err != nil || len(sig) != ed25519.SignatureSize {
		return false
	}
	return ed25519.Verify(ed25519.PublicKey(pub), Ed25519Mensagem(remetente, hash), sig)
}
