# Metodologia de Aprendizagem — Sinaliza

- **Versão:** 1.0
- **Data:** 2026-12-01
- **Coordenação:** `sinaliza-director`
- **Responsáveis:** `sinaliza-libras-pedagogy`, `sinaliza-content-learning-designer`, `sinaliza-product-manager`

---

## 1. Fundamentos Pedagógicos

A metodologia do Sinaliza combina **aquisição de segunda língua (L2) de modalidade espaço-visual**, **aprendizagem ativa**, **microlearning estruturado** e **repetição espaçada baseada em evidência cognitiva**.

### 1.1 Princípios Didáticos Inegociáveis
1. **Pensamento Viso-Espacial, Nunca Português Sinalizado:**
   - O estudante aprende a observar o sinal como unidade linguística completa no espaço tridimensional, e não como "etiqueta gestual de uma palavra em português".
   - Sempre que houver diferença estrutural entre Português e Libras (ausência de artigos, ordem Tópico-Comentário, negação por ENM, verbos direcionais), a explicação destaca explicitamente essa autonomia gramatical.
2. **Observação Integral do Sinalizador:**
   - A compreensão de Libras depende simultaneamente de mãos, orientação, movimento, locação e expressões faciais/corporais. Nenhuma demonstração recorta apenas a mão isolada quando há ENM ou ponto de articulação corporal.
3. **Erro como Parte do Processo (Zero Punição):**
   - Não existem vidas limitantes nem penalizações punitivas. Quando o estudante erra, recebe uma explicação clara do traço visual/linguístico que diferencia as opções e revê o item ao final da lição para consolidar a aprendizagem.
4. **Independência de Reconhecimento Automático por Câmera:**
   - O motor de aprendizagem **não depende** de visão computacional/câmera para validar se uma produção em Libras está correta. Sistemas automáticos de webcam frequentemente ignoram expressões não manuais, orientação espacial ou variações legítimas, gerando falsos positivos/negativos prejudiciais ao aprendizado.
   - O foco do motor digital é desenvolver **compreensão visual sólida, discriminação fonológica, interpretação de ENM, estruturação sintática e retenção contextual**. A prática produtiva presencial ou supervisionada com instrutores e comunidade surda é incentivada como complemento real.

---

## 2. Ciclo Pedagógico de Aprendizagem (Espiral Progressiva)

Cada conteúdo percorre cinco estágios contínuos dentro do Sinaliza:

```mermaid
flowchart LR
    E1["1. Contextualização e Observação Visual"] --> E2["2. Discriminação de Parâmetros e ENM"]
    E2 --> E3["3. Prática Guiada com Feedback Formativo"]
    E3 --> E4["4. Compreensão em Contexto e Consolidação"]
    E4 --> E5["5. Revisão Espaçada de Longo Prazo (SRS)"]
    E5 -->|"Sinal enfraquecido"| E3
```

1. **Contextualização e Observação Visual:** apresentação do objetivo e demonstração em vídeo (velocidade natural `1.0x`, didática `0.75x` e analítica `0.5x`), destacando o contexto comunicativo.
2. **Discriminação de Parâmetros e ENM:** atividades focadas em perceber diferenças reais entre sinais visualmente próximos (pares mínimos de CM, PA, M, O e ENM).
3. **Prática Guiada com Feedback Formativo:** exercícios intercalados com explicação imediata tanto no acerto quanto no erro e reenfileiramento automático dos erros na própria sessão.
4. **Compreensão em Contexto e Consolidação:** interpretação de microdiálogos, situações comunicativas e avaliação de unidade (`checkpoint`) sem pistas de glosa.
5. **Revisão Espaçada (SRS):** reinjeção programada dos sinais no tempo ótimo de retenção via algoritmo SM-2 adaptado no backend Go.

---

## 3. Critérios Objetivos de Domínio

| Nível | Critério de Domínio | Efeito no Sistema |
|---|---|---|
| **Exercício** | Resposta correta validada no servidor Go. | Se incorreta, retorna ao fim da fila da lição até acerto, mantendo registro real da tentativa inicial para cálculo de aproveitamento. |
| **Lição Regular (`standard`)** | Aproveitamento >= **80%** na primeira passagem ou conclusão com 100% após ciclo de recuperação na sessão. | Marca lição como `completed`, desbloqueia a próxima lição da unidade e agenda os sinais praticados no SRS. |
| **Avaliação de Unidade (`checkpoint`)** | Aproveitamento >= **80%** sem consulta à glosa. | Desbloqueia a unidade seguinte e atualiza o progresso de domínio da unidade. |
| **Item de Vocabulário (SRS)** | `repetitions >= 4` e `interval_days >= 14` sem erro recente. | Promove o sinal de `learning`/`reviewing` para `mastered` no painel de progresso. |

---

## 4. Algoritmo de Revisão Espaçada (SM-2 Adaptado)

Executado no backend Go (`internal/review/sm2.go`) com persistência em `user_review_items`:

- **Entrada inicial (após concluir lição):** `ease_factor = 2.50`, `interval_days = 1`, `repetitions = 0`, `mastery_level = 'learning'`, `next_review_at = NOW() + 1 day`.
- **Ao acertar na revisão:**
  - `repetitions == 0` -> `interval_days = 1`
  - `repetitions == 1` -> `interval_days = 3`
  - `repetitions >= 2` -> `interval_days = round(interval_days * ease_factor)`
  - Incrementa `repetitions`; aumenta `ease_factor` em `+0.10` (teto `2.80`).
  - Se `repetitions >= 4` e `interval_days >= 14`: `mastery_level = 'mastered'`; senão `reviewing`.
- **Ao errar na revisão:**
  - Reinicia `repetitions = 0`, `interval_days = 1`, reduz `ease_factor` em `-0.20` (piso `1.30`), define `mastery_level = 'learning'` e agenda `next_review_at = NOW() + 1 day`.

---

## 5. Diretrizes para Expansão Multi-Curso

A metodologia foi desenhada para que novos cursos (ex.: Libras A2, Libras na Saúde, Libras na Educação ou outras línguas) reutilizem integralmente:
- A hierarquia `Curso -> Unidade -> Lição -> Exercício`.
- O ciclo de domínio (>= 80%), reenfileiramento sem punição e revisão espaçada (SRS).
- O fluxo de validação antes da publicação.
Cursos de outras línguas poderão usar extensões de metadados específicas sem alterar o motor central de aprendizagem.
