package fraud

import "time"

func clamp(v float32) float32 {
	if v < 0 {
		return 0
	}

	if v > 1 {
		return 1
	}

	return v
}

func boolToFloat(v bool) float32 {
	if v {
		return 1
	}

	return 0
}

func containsMerchant(merchants []string, merchantId string) bool {
	for _, id := range merchants {
		if id == merchantId {
			return true
		}
	}

	return false
}

func Vectorize(req FraudRequest, norm Normalization, mccRisk map[string]float32) ([14]float32, error) {
	var vector [14]float32

	requestedAt, err := time.Parse(time.RFC3339, req.Transaction.RequestedAt)
	if err != nil {
		return vector, err
	}

	vector[0] = clamp(req.Transaction.Amount / norm.MaxAmount)
	vector[1] = clamp(float32(req.Transaction.Installments) / norm.MaxInstallments)

	if req.Customer.AvgAmount > 0 {
		vector[2] = clamp((req.Transaction.Amount / norm.MaxMerchantAvgAmount) / norm.AmountVsAvgRatio)
	} else {
		vector[2] = 1
	}

	vector[3] = float32(requestedAt.UTC().Hour()) / 23

	weekday := int(requestedAt.UTC().Weekday())
	if weekday == 0 {
		weekday = 6
	} else {
		weekday--
	}
	vector[4] = float32(weekday) / 6

	if req.LastTransaction == nil {
		vector[5] = -1
		vector[6] = -1
	} else {
		lastAt, err := time.Parse(time.RFC3339, req.LastTransaction.Timestamp)
		if err != nil {
			return vector, err
		}

		minutes := float32(requestedAt.Sub(lastAt).Minutes())
		vector[5] = clamp(minutes / norm.MaxMinutes)
		vector[6] = clamp(req.LastTransaction.KmFromCurrent / norm.MaxKm)
	}

	vector[7] = clamp(req.Terminal.KmFromHome / norm.MaxKm)
	vector[8] = clamp(float32(req.Customer.TxCount24h) / norm.MaxTxCount24h)
	vector[9] = boolToFloat(req.Terminal.IsOnline)
	vector[10] = boolToFloat(req.Terminal.CardPresent)

	knownMerchant := containsMerchant(req.Customer.KnownMerchants, req.Merchant.ID)
	if knownMerchant {
		vector[11] = 0
	} else {
		vector[11] = 1
	}

	risk, ok := mccRisk[req.Merchant.MCC]
	if !ok {
		risk = 0.5
	}
	vector[12] = risk

	vector[13] = clamp(req.Merchant.AvgAmount / norm.MaxMerchantAvgAmount)

	return vector, nil
}
