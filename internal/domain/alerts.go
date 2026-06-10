package domain

func AbsDelta(current, baseline int64) int64 {
	if current >= baseline {
		return current - baseline
	}
	return baseline - current
}

func MovementTriggered(current, baseline, threshold int64) (bool, int64) {
	delta := AbsDelta(current, baseline)
	return delta >= threshold, delta
}

func EvaluateRebound(productCode string, closes []DailyClose, threshold int64) SignalEvaluation {
	eval := SignalEvaluation{ProductCode: productCode, Closes: closes}
	if len(closes) < RequiredSignalDays {
		eval.Reason = "not enough history"
		return eval
	}

	last3 := closes[len(closes)-RequiredSignalDays:]
	dayMinus2 := last3[0]
	dayMinus1 := last3[1]
	today := last3[2]

	eval.Ready = true
	eval.Delta = today.DecisionPrice - dayMinus1.DecisionPrice
	if dayMinus2.DecisionPrice <= dayMinus1.DecisionPrice {
		eval.Reason = "no prior daily decline"
		return eval
	}
	if today.DecisionPrice < dayMinus1.DecisionPrice+threshold {
		eval.Reason = "rebound is below threshold"
		return eval
	}
	eval.Fired = true
	eval.Reason = "rebound rule satisfied"
	return eval
}
