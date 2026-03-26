package mpc

import (
	"crypto/rand"
	"encoding/json"
	"os"

	"github.com/bnb-chain/tss-lib/v2/ecdsa/keygen"
	"github.com/cloudflare/circl/hpke"
)

var (
	KemID  = hpke.KEM_X25519_HKDF_SHA256
	kdfID  = hpke.KDF_HKDF_SHA256
	aeadID = hpke.AEAD_AES256GCM
	suite  = hpke.NewSuite(KemID, kdfID, aeadID)
)

// TODO: SaveKeyData(path string, data *keygen.LocalPartySaveData) error
//
//	marshal to JSON and write to file
func SaveKeyData(path string, data *keygen.LocalPartySaveData) error {
	plaintext, err := json.Marshal(data)
	if err != nil {
		return err
	}

	publicKeyBytes := []byte(os.Getenv("MPC_PUBLIC_KEY"))
	publicKey, err := KemID.Scheme().UnmarshalBinaryPublicKey(publicKeyBytes)
	if err != nil {
		return err
	}

	sender, err := suite.NewSender(publicKey, nil)
	if err != nil {
		return err
	}

	enc, sealer, err := sender.Setup(rand.Reader)
	if err != nil {
		return err
	}

	ciphertext, err := sealer.Seal(plaintext, nil)
	if err != nil {
		return err
	}

	output := append(enc, ciphertext...)
	return os.WriteFile(path, output, 0600)
}

func LoadKeyData(path string) (*keygen.LocalPartySaveData, error) {
	fileData, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	encSize := KemID.Scheme().CiphertextSize()
	enc := fileData[:encSize]
	cipherText := fileData[encSize:]

	privateKeyBytes := []byte(os.Getenv("MPC_PRIVATE_KEY"))
	privateKey, err := KemID.Scheme().UnmarshalBinaryPrivateKey(privateKeyBytes)
	if err != nil {
		return nil, err
	}

	receiver, err := suite.NewReceiver(privateKey, nil)
	if err != nil {
		return nil, err
	}

	opener, err := receiver.Setup(enc)
	if err != nil {
		return nil, err
	}

	plaintext, err := opener.Open(cipherText, nil)
	if err != nil {
		return nil, err
	}

	var data keygen.LocalPartySaveData
	if err := json.Unmarshal(plaintext, &data); err != nil {
		return nil, err
	}

	return &data, nil
}
