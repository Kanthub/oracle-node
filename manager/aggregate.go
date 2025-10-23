package manager

import "github.com/roothash-pay/oracle-node/sign"

func aggregateSignaturesAndG2Point(signatures []*sign.G1Point, points []*sign.G2Point) (*sign.G1Point, *sign.G2Point) {
	if len(signatures) == 0 {
		return nil, nil
	}
	var aggSig *sign.G1Point
	var g2Point *sign.G2Point

	for _, sig := range signatures {
		if aggSig == nil {
			aggSig = sig.Clone()
		} else {
			aggSig.Add(sig)
		}
	}

	for _, point := range points {
		if g2Point == nil {
			g2Point = point.Clone()
		} else {
			g2Point.Add(point)
		}
	}

	return aggSig, g2Point
}
