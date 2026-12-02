# Algoritmo de Revisão Espaçada (SRS) — Sinaliza

- **Versão:** 1.0
- **Data:** 2026-12-01
- **Implementação de Referência:** `backend/internal/reviews/sm2.go`, `backend/internal/reviews/reviews.go`, `backend/internal/exercises/exercises.go`
- **Responsáveis:** `sinaliza-libras-pedagogy`, `sinaliza-content-learning-designer`, `sinaliza-backend-data-engineer`

---

## 1. Escolha do Algoritmo: SM-2 Adaptado vs. Caixas de Leitner

O Sinaliza adota uma versão transparente e determinística do **SuperMemo SM-2 adaptado** (em vez de caixas fixas de Leitner) pelos seguintes motivos:
- **Sensibilidade individual à dificuldade:** sinais com pares mínimos sutis ou expressões não manuais complexas exigem revisões mais frequentes que sinais rapidamente fixados; o fator de facilidade (`ease_factor`) ajusta individualmente o ritmo de cada sinal para cada estudante.
- **Zero caixa-preta:** todas as regras são determinísticas, testadas em `backend/internal/reviews/sm2_test.go` e exibidas de forma clara ao estudante na tela `/review` (nível de domínio, fator de facilidade, intervalo atual e próximo agendamento).

---

## 2. Critérios de Entrada na Fila de Revisão

Um sinal entra em `user_review_items` em duas situações reais:
1. **Dificuldade imediata durante uma lição:** ao errar um exercício vinculado a `dictionary_entry_id` em `POST /api/v1/lessons/{lessonId}/exercises/{exerciseId}/attempts`, o sinal é imediatamente agendado com `next_review_at = NOW()`, `interval_days = 1`, `repetitions = 0`, `mastery_level = 'learning'` e redução de `ease_factor` (`-0.15`, piso `1.30`).
2. **Conclusão de lição:** ao concluir uma lição em `POST /api/v1/lessons/{lessonId}/complete`, todos os sinais praticados que ainda não estejam na fila entram com `ease_factor = 2.50`, `interval_days = 1`, `repetitions = 0`, `mastery_level = 'learning'`.

---

## 3. Critérios de Ordenação (Prioridade para Dificuldades)

A consulta `GET /api/v1/reviews/due` retorna sinais com `next_review_at <= NOW()` ordenados por:
1. **`ease_factor ASC`:** sinais nos quais o estudante demonstrou maior dificuldade aparecem primeiro.
2. **`next_review_at ASC`:** entre sinais de mesma dificuldade, os vencidos há mais tempo têm prioridade.

---

## 4. Regras de Atualização (SM-2 Adaptado)

| Resultado da Revisão | `repetitions` | `interval_days` | `ease_factor` | `mastery_level` |
|---|---|---|---|---|
| **Acerto (1ª vez, `reps = 0`)** | `1` | `1` dia | `min(2.80, ease + 0.10)` | `reviewing` |
| **Acerto (2ª vez, `reps = 1`)** | `2` | `3` dias | `min(2.80, ease + 0.10)` | `reviewing` |
| **Acerto (3ª+ vez, `reps >= 2`)** | `reps + 1` | `round(interval * ease)` | `min(2.80, ease + 0.10)` | `mastered` se `reps >= 4` e `interval >= 14`; senão `reviewing` |
| **Erro / Dificuldade** | `0` | `1` dia | `max(1.30, ease - 0.20)` | `learning` |
