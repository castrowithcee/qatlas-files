package admin

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"io"
)

const (
	secretSize = 32
	nonceSize  = 32
	// Each end has a name of its own, so that nobody can send a proof back to who made it.
	proofAsker  = "qfiles: the one that asks"
	proofServer = "qfiles: the one with administrator rights"
)

var errSecret = errors.New("the peer did not prove the secret")

func proofOf(secret []byte, who string, serverNonce, askerNonce []byte) []byte {
	mac := hmac.New(sha256.New, secret)
	_, _ = io.WriteString(mac, who)
	_, _ = mac.Write(serverNonce)
	_, _ = mac.Write(askerNonce)
	return mac.Sum(nil)
}

// proveAsAsker proves secret to the process with more rights and wants the same from it.
func proveAsAsker(conn io.ReadWriter, secret []byte) error {
	theirs := make([]byte, nonceSize)
	if _, err := io.ReadFull(conn, theirs); err != nil {
		return err
	}
	own := make([]byte, nonceSize)
	if _, err := rand.Read(own); err != nil {
		return err
	}
	if _, err := conn.Write(append(own, proofOf(secret, proofAsker, theirs, own)...)); err != nil {
		return err
	}
	proof := make([]byte, sha256.Size)
	if _, err := io.ReadFull(conn, proof); err != nil {
		return err
	}
	if !hmac.Equal(proof, proofOf(secret, proofServer, theirs, own)) {
		return errSecret
	}
	return nil
}

// proveAsServer is for the other end. It proves nothing before the one that asks has.
func proveAsServer(conn io.ReadWriter, secret []byte) error {
	own := make([]byte, nonceSize)
	if _, err := rand.Read(own); err != nil {
		return err
	}
	if _, err := conn.Write(own); err != nil {
		return err
	}
	answer := make([]byte, nonceSize+sha256.Size)
	if _, err := io.ReadFull(conn, answer); err != nil {
		return err
	}
	theirs, proof := answer[:nonceSize], answer[nonceSize:]
	if !hmac.Equal(proof, proofOf(secret, proofAsker, own, theirs)) {
		return errSecret
	}
	_, err := conn.Write(proofOf(secret, proofServer, own, theirs))
	return err
}
