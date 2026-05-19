package fraud

func SearchTop5(query [14]float32, dataset Dataset) float32 {
	quantizedQuery := QuantizeVector(query)
	vectors := dataset.Vectors
	labels := dataset.Labels

	bestDistance := [5]uint64{
		^uint64(0),
		^uint64(0),
		^uint64(0),
		^uint64(0),
		^uint64(0),
	}

	bestLabels := [5]byte{}

	total := len(labels)

	for i := range total {
		offset := i * 14

		d0 := int32(vectors[offset]) - int32(quantizedQuery[0])
		d1 := int32(vectors[offset+1]) - int32(quantizedQuery[1])
		d2 := int32(vectors[offset+2]) - int32(quantizedQuery[2])
		d3 := int32(vectors[offset+3]) - int32(quantizedQuery[3])
		dist := square(d0) + square(d1) + square(d2) + square(d3)

		if dist >= bestDistance[4] {
			continue
		}

		d4 := int32(vectors[offset+4]) - int32(quantizedQuery[4])
		d5 := int32(vectors[offset+5]) - int32(quantizedQuery[5])
		d6 := int32(vectors[offset+6]) - int32(quantizedQuery[6])
		d7 := int32(vectors[offset+7]) - int32(quantizedQuery[7])
		dist += square(d4) + square(d5) + square(d6) + square(d7)

		if dist >= bestDistance[4] {
			continue
		}

		d8 := int32(vectors[offset+8]) - int32(quantizedQuery[8])
		d9 := int32(vectors[offset+9]) - int32(quantizedQuery[9])
		d10 := int32(vectors[offset+10]) - int32(quantizedQuery[10])
		d11 := int32(vectors[offset+11]) - int32(quantizedQuery[11])
		dist += square(d8) + square(d9) + square(d10) + square(d11)

		if dist >= bestDistance[4] {
			continue
		}

		d12 := int32(vectors[offset+12]) - int32(quantizedQuery[12])
		d13 := int32(vectors[offset+13]) - int32(quantizedQuery[13])
		dist += square(d12) + square(d13)

		if dist >= bestDistance[4] {
			continue
		}

		pos := 4

		for pos > 0 && dist < bestDistance[pos-1] {
			bestDistance[pos] = bestDistance[pos-1]
			bestLabels[pos] = bestLabels[pos-1]
			pos--
		}

		bestDistance[pos] = dist
		bestLabels[pos] = labels[i]
	}

	var frauds int

	for _, label := range bestLabels {
		if label == 1 {
			frauds++
		}
	}

	return float32(frauds) / 5
}

func square(value int32) uint64 {
	v := int64(value)
	return uint64(v * v)
}
