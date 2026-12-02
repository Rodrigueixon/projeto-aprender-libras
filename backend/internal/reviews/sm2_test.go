package reviews

import (
	"testing"
	"time"
)

func TestNextSM2_ProgressionAndReset(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	state := SM2State{EaseFactor: 2.50, IntervalDays: 1, Repetitions: 0, MasteryLevel: "learning"}

	// 1o acerto -> 1 dia
	state = NextSM2(state, true, now)
	if state.IntervalDays != 1 || state.Repetitions != 1 || state.MasteryLevel != "reviewing" {
		t.Fatalf("estado após 1o acerto inesperado: %+v", state)
	}

	// 2o acerto -> 3 dias
	state = NextSM2(state, true, now)
	if state.IntervalDays != 3 || state.Repetitions != 2 {
		t.Fatalf("estado após 2o acerto inesperado: %+v", state)
	}

	// 3o e 4o acertos -> promove a mastered
	state = NextSM2(state, true, now)
	state = NextSM2(state, true, now)
	if state.MasteryLevel != "mastered" || state.IntervalDays < 14 {
		t.Fatalf("esperava mastered com intervalo >= 14, obteve: %+v", state)
	}

	// Erro -> reinicia intervalo para 1 dia e reduz ease
	state = NextSM2(state, false, now)
	if state.IntervalDays != 1 || state.Repetitions != 0 || state.MasteryLevel != "learning" {
		t.Fatalf("esperava reset após erro, obteve: %+v", state)
	}
}
