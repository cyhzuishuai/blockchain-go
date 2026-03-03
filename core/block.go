package core

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"io"

	"github.com/cyhzuishuai/blockchain-go/types"
)

type Header struct {
	Version       uint32
	PrevBlockHash types.Hash
	Timestamp     int64
	Height        uint32
	Nonce         uint64
}

func (h *Header) EncodeBinary(w io.Writer) error {
	if err := binary.Write(w, binary.BigEndian, h.Version); err != nil {
		return err
	}
	if err := binary.Write(w, binary.BigEndian, h.PrevBlockHash); err != nil {
		return err
	}
	if err := binary.Write(w, binary.BigEndian, h.Timestamp); err != nil {
		return err
	}
	if err := binary.Write(w, binary.BigEndian, h.Height); err != nil {
		return err
	}
	if err := binary.Write(w, binary.BigEndian, h.Nonce); err != nil {
		return err
	}
	return nil
}

func (h *Header) DecodeBinary(r io.Reader) error {
	if err := binary.Read(r, binary.BigEndian, &h.Version); err != nil {
		return err
	}
	if err := binary.Read(r, binary.BigEndian, &h.PrevBlockHash); err != nil {
		return err
	}
	if err := binary.Read(r, binary.BigEndian, &h.Timestamp); err != nil {
		return err
	}
	if err := binary.Read(r, binary.BigEndian, &h.Height); err != nil {
		return err
	}
	if err := binary.Read(r, binary.BigEndian, &h.Nonce); err != nil {
		return err
	}
	return nil
}

type Block struct {
	Header       Header
	Transactions []Transaction

	hash types.Hash // cached hash of the block  为什么是小写
}

func (b *Block) Hash() types.Hash {

	buf := &bytes.Buffer{}
	b.Header.EncodeBinary(buf)

	if b.hash.IsZero() {
		b.hash = types.Hash(sha256.Sum256(buf.Bytes()))
	}

	return b.hash
}

func (b *Block) EncodeBinary(w io.Writer) error {
	if err := b.Header.EncodeBinary(w); err != nil {
		return err
	}
	if err := binary.Write(w, binary.BigEndian, len(b.Transactions)); err != nil {
		return err
	}
	for _, tx := range b.Transactions {
		if err := tx.EncodeBinary(w); err != nil {
			return err
		}
	}
	return nil
}

func (b *Block) DecodeBinary(r io.Reader) error {
	if err := b.Header.DecodeBinary(r); err != nil {
		return err
	}
	txCount := 0
	if err := binary.Read(r, binary.BigEndian, &txCount); err != nil {
		return err
	}
	b.Transactions = make([]Transaction, len(b.Transactions))
	for i := range b.Transactions {
		if err := b.Transactions[i].DecodeBinary(r); err != nil {
			return err
		}
	}
	return nil
}
