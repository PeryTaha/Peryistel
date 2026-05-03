package main

import (
	"crypto/sha256"
	"math/bits"
)

// FeistelCipher dinamik Feistel şifresini temsil eder
type FeistelCipher struct {
	masterKey []byte
	roundKeys []uint32
	numRounds int
	blockBits int
}

// NewFeistelCipher yeni bir dinamik Feistel şifresi oluşturur
// fixedRounds 0 ise dinamik hesaplanır, >0 ise o değer kullanılır
func NewFeistelCipher(key []byte, blockBits int, fixedRounds ...int) *FeistelCipher {
	fc := &FeistelCipher{
		masterKey: key,
		blockBits: blockBits,
	}

	if len(fixedRounds) > 0 && fixedRounds[0] > 0 {
		fc.numRounds = fixedRounds[0]
	} else {
		hash := sha256.Sum256(key)
		fc.numRounds = 8 + int(hash[0]%17) // 8..24 arası dinamik
	}

	fc.roundKeys = fc.generateRoundKeys(fc.numRounds)
	return fc
}

// generateRoundKeys SHA-256 zinciriyle her tur için anahtar üretir
func (fc *FeistelCipher) generateRoundKeys(numRounds int) []uint32 {
	keys := make([]uint32, numRounds)
	current := fc.masterKey
	for i := 0; i < numRounds; i++ {
		data := append(current, byte(i), byte(i>>8))
		hash := sha256.Sum256(data)
		keys[i] = uint32(hash[0])<<24 | uint32(hash[1])<<16 |
			uint32(hash[2])<<8 | uint32(hash[3])
		current = hash[:]
	}
	return keys
}

// roundFunction dinamik F fonksiyonu — her turda farklı operasyon
func (fc *FeistelCipher) roundFunction(data uint32, roundKey uint32, round int) uint32 {
	switch round % 4 {
	case 0:
		x := data ^ roundKey
		x = bits.RotateLeft32(x, 7)
		x = x * 0x9e3779b9
		return x
	case 1:
		x := data + roundKey
		x = bits.RotateLeft32(x, -11)
		x = x ^ 0xdeadbeef
		return x
	case 2:
		x := data ^ roundKey
		x = sbox(x)
		x = bits.RotateLeft32(x, 13)
		return x
	case 3:
		x := (data ^ roundKey) + (roundKey << 5)
		x = bits.RotateLeft32(x, 3)
		x = x ^ (x >> 16)
		x = x * 0x45d9f3b
		x = x ^ (x >> 16)
		return x
	}
	return data ^ roundKey
}

func sbox(x uint32) uint32 {
	b0 := sboxByte(byte(x))
	b1 := sboxByte(byte(x >> 8))
	b2 := sboxByte(byte(x >> 16))
	b3 := sboxByte(byte(x >> 24))
	return uint32(b3)<<24 | uint32(b2)<<16 | uint32(b1)<<8 | uint32(b0)
}

func sboxByte(b byte) byte {
	b = b ^ (b << 1) ^ (b >> 7)
	b = bits.RotateLeft8(b, 3)
	b = b ^ 0x63
	return b
}

// EncryptBlock 64-bit bloğu şifreler
func (fc *FeistelCipher) EncryptBlock(block uint64) uint64 {
	halfBits := fc.blockBits / 2
	mask := uint32(0xFFFFFFFF)
	L := uint32((block >> uint(halfBits)) & uint64(mask))
	R := uint32(block & uint64(mask))
	for i := 0; i < fc.numRounds; i++ {
		fOut := fc.roundFunction(R, fc.roundKeys[i], i)
		newR := L ^ fOut
		L = R
		R = newR
	}
	return (uint64(L) << uint(halfBits)) | uint64(R)
}

// DecryptBlock şifrelenmiş bloğu çözer
func (fc *FeistelCipher) DecryptBlock(block uint64) uint64 {
	halfBits := fc.blockBits / 2
	mask := uint32(0xFFFFFFFF)
	L := uint32((block >> uint(halfBits)) & uint64(mask))
	R := uint32(block & uint64(mask))
	for i := fc.numRounds - 1; i >= 0; i-- {
		fOut := fc.roundFunction(L, fc.roundKeys[i], i)
		newL := R ^ fOut
		R = L
		L = newL
	}
	return (uint64(L) << uint(halfBits)) | uint64(R)
}

// EncryptBytes byte dilimini şifreler (PKCS7 padding)
func (fc *FeistelCipher) EncryptBytes(data []byte) []byte {
	padded := pkcs7Pad(data, 8)
	result := make([]byte, len(padded))
	for i := 0; i < len(padded); i += 8 {
		block := bytesToUint64(padded[i : i+8])
		encrypted := fc.EncryptBlock(block)
		uint64ToBytes(encrypted, result[i:i+8])
	}
	return result
}

// DecryptBytes şifrelenmiş byte dilimini çözer
func (fc *FeistelCipher) DecryptBytes(data []byte) ([]byte, error) {
	if len(data)%8 != 0 {
		return nil, nil
	}
	result := make([]byte, len(data))
	for i := 0; i < len(data); i += 8 {
		block := bytesToUint64(data[i : i+8])
		decrypted := fc.DecryptBlock(block)
		uint64ToBytes(decrypted, result[i:i+8])
	}
	return pkcs7Unpad(result), nil
}

func pkcs7Pad(data []byte, blockSize int) []byte {
	padding := blockSize - (len(data) % blockSize)
	padded := make([]byte, len(data)+padding)
	copy(padded, data)
	for i := len(data); i < len(padded); i++ {
		padded[i] = byte(padding)
	}
	return padded
}

func pkcs7Unpad(data []byte) []byte {
	if len(data) == 0 {
		return data
	}
	padding := int(data[len(data)-1])
	if padding > len(data) || padding == 0 {
		return data
	}
	return data[:len(data)-padding]
}

func bytesToUint64(b []byte) uint64 {
	return uint64(b[0])<<56 | uint64(b[1])<<48 | uint64(b[2])<<40 | uint64(b[3])<<32 |
		uint64(b[4])<<24 | uint64(b[5])<<16 | uint64(b[6])<<8 | uint64(b[7])
}

func uint64ToBytes(v uint64, b []byte) {
	b[0] = byte(v >> 56)
	b[1] = byte(v >> 48)
	b[2] = byte(v >> 40)
	b[3] = byte(v >> 32)
	b[4] = byte(v >> 24)
	b[5] = byte(v >> 16)
	b[6] = byte(v >> 8)
	b[7] = byte(v)
}
