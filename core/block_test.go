package core

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/cyhzuishuai/blockchain-go/types"
	"github.com/stretchr/testify/assert"
)

func TestHeader_Encode_Decode(t *testing.T) {
	h := &Header{
		Version:       1,
		PrevBlockHash: types.RandomHash(),
		Timestamp:     time.Now().UnixNano(),
		Height:        10,
		Nonce:         12313,
	}

	buf := &bytes.Buffer{}
	assert.Nil(t, h.EncodeBinary(buf))

	hDecode := &Header{}
	assert.Nil(t, hDecode.DecodeBinary(buf))
	assert.Equal(t, h, hDecode)
}

func TestBlock_Encode_Decode(t *testing.T) {
	b := &Block{
		Header: Header{
			Version:       1,
			PrevBlockHash: types.RandomHash(),
			Timestamp:     time.Now().UnixNano(),
			Height:        10,
			Nonce:         12313,
		},
		Transactions: nil,
	}

	buf := &bytes.Buffer{}
	assert.Nil(t, b.EncodeBinary(buf))

	bDecode := &Block{}
	assert.Nil(t, bDecode.DecodeBinary(buf))
	assert.Equal(t, b, bDecode)
	fmt.Printf("b: %+v\n", b)
	fmt.Printf("bDecode: %+v\n", bDecode)
}

func TestBlockHash(t *testing.T) {
	b := &Block{
		Header: Header{
			Version:       1,
			PrevBlockHash: types.RandomHash(),
			Timestamp:     time.Now().UnixNano(),
			Height:        10,
			Nonce:         12313,
		},
		Transactions: nil,
	}

	h := b.Hash()

	assert.False(t, h.IsZero())

	fmt.Println("h:", h.String())
}
