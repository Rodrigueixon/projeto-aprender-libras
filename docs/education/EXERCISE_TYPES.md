# Catálogo de Tipos de Exercícios — Sinaliza

- **Versão:** 1.0
- **Data:** 2026-12-01
- **Coordenação:** `sinaliza-director`
- **Responsáveis:** `sinaliza-libras-pedagogy`, `sinaliza-content-learning-designer`, `sinaliza-product-manager`

Este documento especifica os 9 modelos pedagógicos de exercícios suportados pelo motor de aprendizagem do Sinaliza (backend Go + PostgreSQL + player Next.js), garantindo rigor linguístico, acessibilidade sem áudio e independência de reconhecimento por câmera.

---

## 1. Regras Transversais a Todos os Exercícios

1. **Zero vazamento de resposta:** `GET /api/v1/lessons/{lessonId}` nunca envia `is_correct`. Em exercícios de reconhecimento, `show_gloss_hint` é obrigatoriamente `false` (a glosa só é exibida no feedback pós-resposta).
2. **Enunciado neutro:** nenhum enunciado pode descrever literalmente a resposta (ex.: proibido perguntar qual letra é descrevendo "formato de L").
3. **Distratores pedagogicamente relevantes:** alternativas incorretas devem ser plausíveis (ex.: sinais da mesma unidade ou pares mínimos), evitando opções absurdas ou pegadinhas artificiais.
4. **Feedback explicativo obrigatório:** toda alternativa possui `feedback_explanation` esclarecendo o parâmetro visual, a ENM ou a regra gramatical envolvida.
5. **Acessibilidade completa:** operável por mouse, toque e teclado (`1`–`4`, setas, `Enter`, `Espaço` para pausar/retomar vídeo, `Esc` para sair), sem dependência de som.

---

## 2. Especificação dos 9 Modelos de Exercício

### 2.1 Reconhecimento de Sinais Apresentados em Vídeo (`sign_recognition`)
- **Objetivo pedagógico:** desenvolver percepção visual imediata de sinais isolados ou em sintagma curto.
- **Apresentação:** vídeo demonstrativo em loop com controles de velocidade (`0.5x`, `0.75x`, `1.0x`) + 4 alternativas textuais de significado contextual em português.
- **Validação no motor Go:** comparação de `selected_option_id` contra `exercise_options.is_correct`.
- **Feedback:** exibe a glosa do sinal, a tradução contextual e destaca o traço visual que diferencia a opção escolhida da correta.

### 2.2 Associação entre Sinal e Significado (`sign_meaning_match`)
- **Objetivo pedagógico:** construir vínculo direto entre forma visual e conceito, reduzindo dependência excessiva da tradução textual.
- **Variações suportadas via `config_json.direction`:**
  - `sign_to_image`: vídeo do sinal -> seleção entre 4 imagens/ilustrações representativas (com `alt` acessível que não entrega a resposta).
  - `meaning_to_sign`: conceito/imagem -> seleção entre 3 vídeos curtos de sinais.
- **Validação no motor Go:** comparação de `selected_option_id` contra `exercise_options.is_correct`.

### 2.3 Identificação de Características de um Sinal (`parameter_identification`)
- **Objetivo pedagógico:** desenvolver consciência fonológica dos 5 parâmetros da Libras (CM, PA, M, O, ENM).
- **Apresentação:** vídeo de um sinal (ou comparação lado a lado de dois sinais em par mínimo) perguntando qual parâmetro os diferencia ou qual característica (ex.: ponto de articulação ou orientação da palma) está presente.
- **Validação no motor Go:** comparação de `selected_option_id` + `config_json.target_parameter` (`cm | pa | m | o | enm`).

### 2.4 Compreensão de Situações Comunicativas (`communicative_situation`)
- **Objetivo pedagógico:** avaliar compreensão pragmática em interações reais (cumprimentos, pedidos de informação, apresentações).
- **Apresentação:** vídeo curto de uma situação ou microdiálogo em Libras -> pergunta sobre o que foi comunicado ou qual resposta é adequada àquela situação.
- **Validação no motor Go:** `selected_option_id` contra `exercise_options.is_correct`, com feedback explicando o contexto pragmático e cultural.

### 2.5 Interpretação de Expressões Não Manuais (`non_manual_expression`)
- **Objetivo pedagógico:** treinar a leitura gramatical das expressões faciais e corporais (diferenciação entre afirmação, pergunta sim/não, pergunta aberta, negação e intensidade).
- **Apresentação:** vídeo com enquadramento nítido de rosto e torso (obrigatório `requires_full_torso_frame = true`) -> estudante identifica a intenção gramatical expressa pela ENM (ex.: "O sinalizador está fazendo uma pergunta ou afirmando?").
- **Validação no motor Go:** `selected_option_id`, com feedback apontando o marcador não manual observado (sobrancelhas, movimento de cabeça, postura).

### 2.6 Identificação de Sinais em Contexto (`sign_in_context`)
- **Objetivo pedagógico:** capacitar o estudante a reconhecer um sinal alvo inserido em uma frase sinalizada contínua, e não apenas isolado.
- **Apresentação:** vídeo de uma frase curta em Libras + pergunta focada em um elemento específico da frase (ex.: tempo, sujeito, lugar ou ação sinalizada).
- **Validação no motor Go:** `selected_option_id` com opção de rever o vídeo em `0.5x` ou `0.75x`.

### 2.7 Ordenação de Elementos de uma Estrutura (`structure_ordering`)
- **Objetivo pedagógico:** consolidar a sintaxe própria da Libras (ex.: Tópico-Comentário, posicionamento de marcadores temporais no início, ausência de artigos do português).
- **Apresentação:** contexto comunicativo (texto ou vídeo de referência) + conjunto embaralhado de blocos de glosas/conceitos (`config_json.tokens`) que o estudante organiza na ordem adequada em Libras (operável por clique, teclado ou arrastar).
- **Validação no motor Go:** compara a sequência enviada (`ordered_tokens`) contra lista de **ordens gramaticalmente aceitas** em `config_json.accepted_orders` (reconhecendo que a Libras admite mais de uma ordenação válida em determinados contextos, sem rigidez artificial).

### 2.8 Revisão de Vocabulário (`vocabulary_review`)
- **Objetivo pedagógico:** reforçar retenção de longo prazo de sinais já estudados dentro do módulo `/review` (SRS).
- **Apresentação:** reutiliza os formatos `sign_recognition`, `sign_meaning_match` e `non_manual_expression` alimentados dinamicamente pela fila `GET /api/v1/reviews/due`.
- **Validação no motor Go:** `POST /api/v1/reviews/{itemId}/submit` atualiza `ease_factor`, `interval_days`, `repetitions`, `mastery_level` e `next_review_at`.

### 2.9 Avaliações de Consolidação (`unit_checkpoint`)
- **Objetivo pedagógico:** verificar domínio integrado de todos os objetivos de uma unidade antes de liberar a unidade seguinte.
- **Apresentação:** lição do tipo `checkpoint` combinando exercícios de reconhecimento, parâmetros, ENM, contexto e estruturação sintática, **sem dicas de glosa** e com nota mínima configurável (`min_mastery_percent = 80`).
- **Validação no motor Go:** avaliado em `POST /api/v1/lessons/{lessonId}/complete`; se aprovado (>= 80%), desbloqueia a próxima unidade; se abaixo de 80%, indica quais tópicos/sinais precisam de revisão antes de tentar novamente.

---

## 3. Mapeamento para o Banco de Dados (`exercises.exercise_type`)

Os 9 modelos mapeiam de forma limpa para o enum/check de `exercises.exercise_type` (alinhando `ADR-003-DATABASE.md` ao motor de aprendizagem):
- `sign_recognition`
- `sign_meaning_match`
- `parameter_identification`
- `communicative_situation`
- `non_manual_expression`
- `sign_in_context`
- `structure_ordering`
- (Revisão de vocabulário utiliza a fila `user_review_items` sobre os exercícios/sinais existentes; Avaliações de consolidação utilizam `lessons.lesson_type = 'checkpoint'`.)
