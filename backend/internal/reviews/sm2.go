package reviews

import (
	"math"
	"time"
)

// SM2State representa o estado de repetição espaçada de um item de vocabulário.
type SM2State struct {
	EaseFactor   float64
	IntervalDays int
	Repetitions  int
	MasteryLevel string
	NextReviewAt time.Time
}

// NextSM2 aplica o algoritmo SM-2 adaptado para Libras (docs/education/LEARNING_METHODOLOGY.md).
func NextSM2(current SM2State, isCorrect bool, now time.Time) SM2State {
	ease := current.EaseFactor
	if ease < 1.30 {
		ease = 2.50
	}

	if !isCorrect {
		ease = math.Max(1.30, round2(ease-0.20))
		return SM2State{
			EaseFactor:   ease,
			IntervalDays: 1,
			Repetitions:  0,
			MasteryLevel: "learning",
			NextReviewAt: now.Add(24 * time.Hour),
		}
	}

	reps := current.Repetitions
	var interval int
	switch reps {
	case 0:
		interval = 1
	case 1:
		interval = 3
	default:
		interval = int(math.Round(float64(current.IntervalDays) * ease))
		if interval < 1 {
			interval = 1
		}
	}

	reps++
	ease = math.Min(2.80, round2(ease+0.10))

	mastery := "reviewing"
	if reps >= 4 && interval >= 14 {
		mastery = "mastered"
	}

	return SM2State{
		EaseFactor:   ease,
		IntervalDays: interval,
		Repetitions:  reps,
		MasteryLevel: mastery,
		NextReviewAt: now.Add(time.Duration(interval) * 24 * time.Hour),
	}
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
