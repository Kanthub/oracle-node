package utils

import (
	"log"
	"math/big"

	"github.com/consensys/gnark-crypto/ecc/bn254/fr"
	"golang.org/x/crypto/sha3"

	frhashmimc "github.com/consensys/gnark-crypto/ecc/bn254/fr/mimc"
)

type Circuit struct {

	// Public inputs (ordering is important! gnark processes public inputs in the declared order)
	PolicyID *big.Int
	Version  *big.Int

	// Private inputs (order is flexible)
	Name       *big.Int
	Age        *big.Int
	Nation     *big.Int
	Address    *big.Int
	IdentityID *big.Int
	AttrValue  *big.Int
	DID        *big.Int
}

// ComputeLocalDID computes the DID locally using the exact same
// hashing scheme used in the witness constructor.
// The returned *big.Int can be compared with the DID provided by the Oracle.
func ComputeLocalDID(
	name, nation, address string,
	age, identityID int64,
	attrValue []byte, // fingerprint bytes
) *big.Int {

	// Convert integers to bytes
	ageBytes := big.NewInt(age).Bytes()
	idBytes := big.NewInt(identityID).Bytes()

	// Keccak256(name + nation + address + age + identityID + attrValue)
	hasher := sha3.NewLegacyKeccak256()
	hasher.Write([]byte(name))
	hasher.Write([]byte(nation))
	hasher.Write([]byte(address))
	hasher.Write(ageBytes)
	hasher.Write(idBytes)
	hasher.Write(attrValue)

	sum := hasher.Sum(nil)

	didInt := new(big.Int).SetBytes(sum)
	log.Printf("Locally computed DID (decimal): %s\n", didInt.String())
	return didInt
}

func ComputeCommitment(
	policyID, version int64,
	name, nation, address string,
	age, identityID int64,
	attrValue []byte,
	did *big.Int,
) *big.Int {

	// 为了避免和电路不一致，这里直接复用 NewAssignmentCircuit 的逻辑，
	// 保证 Name/Nation/Address/IdentityID/AttrValue/DID 的 Keccak 预处理完全一致。
	assignment, err := NewAssignmentCircuit(
		policyID, version,
		name, nation, address,
		age, identityID,
		attrValue,
		did,
	)
	if err != nil {
		log.Fatalf("ComputeCommitment: failed to build assignment: %v", err)
	}

	// 从 assignment 里把各字段按电路里的顺序取出来
	//（在 NewAssignmentCircuit 中，这些字段都被赋值为 *big.Int）
	getBig := func(v interface{}) *big.Int {
		if v == nil {
			log.Fatalf("ComputeCommitment: got nil field in assignment")
		}
		bi, ok := v.(*big.Int)
		if !ok {
			log.Fatalf("ComputeCommitment: expected *big.Int, got %T", v)
		}
		return bi
	}

	inputs := []*big.Int{
		getBig(assignment.PolicyID),
		getBig(assignment.Version),
		getBig(assignment.Name),
		getBig(assignment.Age),
		getBig(assignment.Nation),
		getBig(assignment.Address),
		getBig(assignment.IdentityID),
		getBig(assignment.AttrValue),
		getBig(assignment.DID),
	}

	// 使用 gnark-crypto 的 MiMC（bn254/fr）做哈希，
	// 这和 gnark/std/hash/mimc gadget 底层是一套参数。
	h := frhashmimc.NewMiMC()

	// 把每个 field element 规范化成 fr.Element 再写入
	for _, x := range inputs {
		var fe fr.Element
		fe.SetBigInt(x)       // big.Int -> F_r 元素
		h.Write(fe.Marshal()) // 以标准字节编码写入
	}

	sum := h.Sum(nil)

	// 输出也是一个 F_r 元素（字段内的 hash 值）
	var out fr.Element

	sumBigInt := new(big.Int).SetBytes(sum)
	sumBigInt.Mod(sumBigInt, fr.Modulus()) // reduce into field
	out.SetBigInt(sumBigInt)

	C := out.BigInt(new(big.Int))
	log.Printf("Locally computed Commitment C (decimal): %s\n", C.String())
	return C
}

// AssignmentCircuit is the witness constructor used on the user side.
// It is responsible for converting all fields (string / number / bytes)
// into field elements (big.Int) inside the circuit.
func NewAssignmentCircuit(
	policyID, version int64,
	name, nation, address string,
	age, identityID int64,
	attrValue []byte, // fingerprint features (bytes)
	did *big.Int,
) (*Circuit, error) {

	// 1. Helper: Keccak256(bytes) → *big.Int
	toBigInt := func(data []byte) *big.Int {
		h := sha3.NewLegacyKeccak256()
		h.Write(data)
		sum := h.Sum(nil)
		return new(big.Int).SetBytes(sum)
	}

	// 2. Hash string fields
	nameInt := toBigInt([]byte(name))
	nationInt := toBigInt([]byte(nation))
	addressInt := toBigInt([]byte(address))

	// 3. Process numeric fields
	ageBytes := big.NewInt(age).Bytes()
	ageInt := big.NewInt(age) // Do NOT hash for age; it's a raw value used for comparison

	idBytes := big.NewInt(identityID).Bytes()
	identityInt := toBigInt(idBytes)

	// 4. AttrValue (fingerprint) raw bytes → hash
	attrInt := toBigInt(attrValue)

	// 5. DID: hash the concatenation of original fields
	//    Keccak256(name + nation + address + age + identityID + attrValue)
	didHasher := sha3.NewLegacyKeccak256()
	didHasher.Write([]byte(name))
	didHasher.Write([]byte(nation))
	didHasher.Write([]byte(address))
	didHasher.Write(ageBytes)
	didHasher.Write(idBytes)
	didHasher.Write(attrValue)
	didSum := didHasher.Sum(nil)
	didInt := new(big.Int).SetBytes(didSum)
	log.Printf("Constructed DID (decimal): %s\n", didInt.String())

	if did.Cmp(didInt) != 0 {
		log.Fatalf("did not match")
	}

	// 6. Construct the assignment
	assign := &Circuit{
		PolicyID: big.NewInt(policyID),
		Version:  big.NewInt(version),

		Name:       nameInt,
		Age:        ageInt,
		Nation:     nationInt,
		Address:    addressInt,
		IdentityID: identityInt,
		AttrValue:  attrInt,
		DID:        didInt,
	}

	return assign, nil
}

func BuildKycMsgHash(
	did *big.Int,
	commitment *big.Int,
	policyID, version int64,
) []byte {

	// Keccak256( did || commitment || policyID || version )
	hasher := sha3.NewLegacyKeccak256()

	hasher.Write(did.Bytes())
	hasher.Write(commitment.Bytes())
	hasher.Write(big.NewInt(policyID).Bytes())
	hasher.Write(big.NewInt(version).Bytes())

	sum := hasher.Sum(nil)

	msgHashInt := new(big.Int).SetBytes(sum)
	log.Printf("Constructed KYC MsgHash (decimal): %s\n", msgHashInt.String())
	return sum
}
