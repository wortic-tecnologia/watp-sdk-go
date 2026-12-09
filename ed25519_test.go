package watp

import (
	"crypto/ed25519"
	"encoding/hex"
	"testing"
)

// Vetor 1 da RFC 8032 (mensagem vazia), o mesmo da referência do protocolo.
func TestEd25519RFC8032(t *testing.T) {
	semente, _ := hex.DecodeString("9d61b19deffd5a60ba844af492ec2cc44449c5697b326919703bac031cae7f60")
	chave := ed25519.NewKeyFromSeed(semente)
	sig := ed25519.Sign(chave, []byte{})
	if hex.EncodeToString(sig) != "e5564300c360ac729086e2cc806e828a84877f1eb8e5d974d873e065224901555fb8821590a33bacc61e39701cf9b46bd25bf5f0595bbe24655141438e7a100b" {
		t.Fatalf("assinatura da RFC 8032 não bate: %x", sig)
	}
}

// Vetor cruzado: semente de sete bytes, remetente no-a. Gerado com outra implementação (Node, OpenSSL) e conferido aqui.
func TestEd25519VetorCruzado(t *testing.T) {
	semente := make([]byte, 32)
	for i := range semente {
		semente[i] = 7
	}
	hash := "4c5ee5b2dc6a546afe29b11a0e7d20dd41d7dd61bcca4b119a1310c8c3b54475"
	assinatura, err := SignNodeEd25519(semente, "no-a", hash)
	if err != nil {
		t.Fatal(err)
	}
	if assinatura != "ed25519=6c456d4115709eb642f3e9c59c68a03121ea8e065b6528cca1ca4fcb70d54138f0e4a25af6698334be6fc9df35f5da55ceb8cab6f8b728e0987698a1717e8500" {
		t.Fatalf("assinatura do nó diverge do vetor: %s", assinatura)
	}
	pub, _ := hex.DecodeString("ea4a6c63e29c520abef5507b132ec5f9954776aebebe7b92421eea691446d22c")
	if !VerifyNodeEd25519(pub, "no-a", hash, assinatura) {
		t.Fatal("a assinatura do vetor não confere")
	}
	if VerifyNodeEd25519(pub, "no-b", hash, assinatura) {
		t.Fatal("troca de remetente deveria quebrar a assinatura")
	}
}
