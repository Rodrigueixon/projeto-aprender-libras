# Estrutura Pedagógica e Curricular de Libras — Sinaliza

- **Versão:** 1.0
- **Data:** 2026-12-01
- **Responsáveis:** `sinaliza-libras-pedagogy`, `sinaliza-content-learning-designer`
- **Coordenação:** `sinaliza-director`

> **NOTA DE RIGOR LINGUÍSTICO (OBRIGATÓRIA):**
> Este documento define a estrutura curricular, os modelos de atividades, os critérios de domínio e o protocolo de produção e validação de conteúdo. **Nenhum sinal individual, glosa definitiva ou descrição articulatória neste documento deve ser publicado como material didático final sem gravação e validação por pessoas surdas fluentes e educadores de Libras qualificados.**

---

## 1. Fundamentos Linguísticos da Libras no Sinaliza

A Língua Brasileira de Sinais (Lei Federal nº 10.436/2002 e Decreto nº 5.626/2005) é uma língua natural, autônoma e de modalidade **viso-espacial**. Todo o currículo do Sinaliza respeita:

1. **Os Cinco Parâmetros Fonológicos:**
   - **Configuração de Mão (CM):** forma adotada pela(s) mão(s) na articulação.
   - **Ponto de Articulação / Locação (PA):** região do corpo ou do espaço neutro onde o sinal ocorre.
   - **Movimento (M):** presença ou ausência de movimento, direção, trajetória, repetição e intensidade.
   - **Orientação da Palma (O):** direção para a qual a palma se volta durante o sinal.
   - **Expressões Não Manuais (ENM):** movimentos de sobrancelhas, olhos, bochechas, boca, cabeça e tronco com valor gramatical (interrogação, negação, intensidade, tópico) e lexical.
2. **Proibição de Português Sinalizado:**
   - A plataforma não ensina tradução palavra por palavra do português.
   - Ensina progressivamente a ausência de artigos definidos/indefinidos, o uso do espaço neutro, verbos com concordância direcional, incorporação de negação e estruturas como Tópico-Comentário.
3. **Papel Real da Datilologia (Alfabeto Manual):**
   - Ensinada como recurso complementar para nomes próprios, siglas e empréstimos linguísticos sem sinal estabelecido — nunca como forma de conversar letra por letra.
4. **Enquadramento Visual Completo:**
   - Todos os vídeos demonstrativos devem mostrar **mãos, torso e rosto** do sinalizador, com fundo neutro, roupa lisa em contraste com o tom de pele e iluminação uniforme.

---

## 2. Correções Pedagógicas Obrigatórias Identificadas na Auditoria

Antes de popular o banco de dados real com o curso inicial, os seguintes erros encontrados em `src/services/mock/curriculumData.ts` e `LessonPlayerClient.tsx` ficam formalmente proibidos:

1. **Entrega da resposta na tela da pergunta:** `show_gloss_hint` deve ser `false` em exercícios de reconhecimento (`sign_to_text`, `sign_to_image`). A glosa só aparece no feedback pós-resposta ou no dicionário.
2. **Enunciado que revela a resposta:** enunciados nunca devem descrever literalmente a resposta (como *"dedos estendidos em formato de 'L'"* para perguntar qual letra é).
3. **Incoerência entre unidade/lição e conteúdo:** cada sinal deve pertencer estritamente ao recorte temático da lição (ex.: Letra K pertence ao bloco A–M, nunca a N–Z).
4. **Vídeos simulados:** nenhum exercício pode ser publicado em produção sem vídeo real validado.

---

## 3. Arquitetura Curricular — Curso 1: Libras Fundamentos de Comunicação (Nível A1)

Estrutura projetada para sessões de microlearning de 3 a 5 minutos, com progressão do reconhecimento visual básico à compreensão comunicativa contextual:

### Unidade 1 — Datilologia e Uso Real do Alfabeto Manual
- **Objetivo de aprendizagem:** reconhecer e diferenciar configurações de mão do alfabeto manual e compreender quando utilizar a soletração rítmica.
- **Lições:**
  1. `U1-L1`: Letras A até G (configurações estáticas iniciais e contrastes básicos de CM).
  2. `U1-L2`: Letras H até N (introdução de movimentos e orientações distintas — ex.: H, J, K).
  3. `U1-L3`: Letras O até U (contrastes de abertura de dedos e orientação).
  4. `U1-L4`: Letras V até Z e Soletração Rítmica (uso correto em nomes próprios; distinção entre datilologia e sinal lexical).
  5. `U1-L5`: Avaliação de Domínio da Unidade 1 (`checkpoint`).

### Unidade 2 — Saudações, Cortesia e Apresentação Pessoal
- **Objetivo de aprendizagem:** compreender e responder a cumprimentos cotidianos e apresentar-se respeitando convenções da comunidade surda.
- **Lições:**
  1. `U2-L1`: Cumprimentos Cotidianos (saudações de chegada/despedida e períodos do dia).
  2. `U2-L2`: Cortesia e Interação Inicial (agradecimento, pedido de licença, desculpa, confirmação/negação com ENM).
  3. `U2-L3`: Apresentação e Identidade Surda (perguntar e dizer o nome, conceito cultural do sinal pessoal / batismo de sinal).
  4. `U2-L4`: Introdução Prática aos 5 Parâmetros (comparação visual de pares mínimos que mudam de significado ao alterar CM, PA, M, O ou ENM).
  5. `U2-L5`: Avaliação de Domínio da Unidade 2 (`checkpoint`).

### Unidade 3 — Numerais, Quantidades e Tempo Cotidiano
- **Objetivo de aprendizagem:** diferenciar numerais cardinais de numerais de contagem/quantidade e situar eventos básicos no tempo.
- **Lições:**
  1. `U3-L1`: Numerais de 0 a 10 (atenção à diferença entre numeral cardinal e quantidade em Libras).
  2. `U3-L2`: Dias da Semana e Noções Temporais (ontem, hoje, amanhã — linha do tempo espacial em Libras).
  3. `U3-L3`: Contextos Práticos de Quantidade e Horário.
  4. `U3-L4`: Avaliação de Domínio da Unidade 3 (`checkpoint`).

### Unidade 4 — Cotidiano, Pessoas e Primeiras Frases em Libras
- **Objetivo de aprendizagem:** compreender relações familiares/cotidianas e estruturar enunciados curtos respeitando a sintaxe da Libras (sem português sinalizado).
- **Lições:**
  1. `U4-L1`: Pessoas, Pronomes e Apontação no Espaço Neutro.
  2. `U4-L2`: Família e Convivência Diária.
  3. `U4-L3`: Verbos Cotidianos e Marcação de Pergunta/Negação (ENM obrigatória).
  4. `U4-L4`: Estruturação de Frases Curtas (ordem Tópico-Comentário).
  5. `U4-L5`: Avaliação de Domínio da Unidade 4 (`checkpoint`).

---

## 4. Modelos de Exercícios e Regras de Feedback Formativo

| Tipo (`exercise_type`) | Dinâmica | Foco Pedagógico | Regra de Qualidade |
|---|---|---|---|
| `sign_to_text` | Vídeo do sinal -> 4 opções textuais | Reconhecimento visual e significado | Glosa oculta na pergunta; distratores plausíveis da mesma unidade |
| `sign_to_image` | Vídeo do sinal -> grade de imagens/cenas | Associação direta visual-conceitual sem mediação excessiva do português | Imagens claras, acessíveis com `alt` descritivo que não entrega a resposta |
| `text_to_sign` | Contexto/conceito -> 3 vídeos curtos | Discriminação ativa entre sinais visualmente próximos | Vídeos padronizados com mesmo enquadramento e fundo |
| `parameter_id` | Vídeo do sinal -> identificar CM, PA, M, O ou ENM | Consciência fonológica da Libras | Usar pares mínimos validados por especialista |
| `word_order` | Contexto -> ordenar blocos de glosas/conceitos | Sintaxe da Libras (Tópico-Comentário, ausência de artigos) | Explicar claramente no feedback por que a ordem difere do português |
| `context_comprehension` | Microdiálogo em vídeo -> resposta adequada | Compreensão pragmática e uso real | Priorizar situações cotidianas autênticas |

**Regras de Feedback:**
- Todo erro explica o contraste visual/linguístico entre a opção escolhida e a correta, e reenfileira a questão ao final da lição sem punição de vidas.
- Todo acerto oferece reforço breve e objetivo (ex.: destacando a ENM ou o ponto de articulação observado).

---

## 5. Critérios de Domínio e Revisão Espaçada (SRS)

1. **Conclusão de Lição:** aproveitamento mínimo de **80%** na primeira passagem ou conclusão com 100% após ciclo de recuperação dos erros na mesma sessão.
2. **Aprovação em Unidade (`checkpoint`):** aproveitamento mínimo de **80%** sem consulta à glosa.
3. **Motor de Revisão Espaçada (SM-2 adaptado no backend Go):**
   - Cada sinal praticado entra em `user_review_items` com `ease_factor = 2.50`, `interval_days = 1`, `repetitions = 0`, `mastery_level = 'learning'`.
   - **Acerto na revisão:**
     - `repetitions == 0` -> `interval_days = 1`
     - `repetitions == 1` -> `interval_days = 3`
     - `repetitions >= 2` -> `interval_days = round(interval_days * ease_factor)`
     - Incrementa `repetitions`; ajusta `ease_factor` (mínimo `1.30`, máximo `2.80`).
     - Quando `repetitions >= 4` e `interval_days >= 14`, promove `mastery_level = 'mastered'`.
   - **Erro na revisão:**
     - Reinicia `repetitions = 0`, `interval_days = 1`, reduz `ease_factor` em `0.20` (mínimo `1.30`) e define `mastery_level = 'learning'`.

---

## 6. Estrutura do Dicionário Visual de Libras

Cada entrada validada em `/dictionary` exibe:
- Vídeo principal (ângulo frontal) e opcionalmente ângulo lateral, com loop e velocidades `0.5x`, `0.75x`, `1.0x`.
- Termo contextual em português e transcrição em glosa.
- Categoria temática e unidade de origem.
- Ficha dos 5 parâmetros (CM, PA, M, O, ENM).
- Exemplo de uso contextual e notas de variação regional (quando existentes).
- Crédito do sinalizador e selo discreto de validação linguística.

---

## 7. Protocolo de Validação Linguística, Origem e Direitos de Mídia

1. **Fluxo de Estados Obrigatório:**
   - `draft` (rascunho estrutural) -> `in_review` (submetido à avaliação linguística) -> `validated` (aprovado para publicação a estudantes).
2. **Critério de Validação:**
   - Participação preferencial e recomendada de **pessoas surdas fluentes** na sinalização/gravação e revisão por **educadores ou pesquisadores de Libras** (ex.: docentes de Letras-Libras, instrutores surdos ou núcleos de acessibilidade universitários, como da própria UESB).
3. **Especificação Técnica de Gravação:**
   - Enquadramento: cintura até acima da cabeça, com margem lateral para sinais amplos.
   - Fundo liso neutro, iluminação frontal suave, vestimenta lisa contrastante e sem acessórios que ocultem as mãos.
   - Entrega em WebM (VP9) e MP4 (H.264), sem faixa de áudio desnecessária, duração típica de 2 a 6 segundos.
4. **Governança Jurídica de Mídia:**
   - Todo registro em `media_assets` exige preenchimento de `signaler_credit`, `license_type` (ex.: `CC-BY-4.0`, `institutional_uesb`) e `consent_reference` (referência ao termo de cessão de uso de imagem).
5. **Referências Bibliográficas Recomendadas para Fundamentação:**
   - QUADROS, R. M.; KARNOPP, L. B. *Língua de Sinais Brasileira: estudos linguísticos*. Artmed.
   - FELIPE, T. A. *Libras em Contexto: curso básico*. MEC/FENEIS.
   - FERREIRA BRITO, L. *Por uma gramática de línguas de sinais*. Tempo Brasileiro.
   - CAPOVILLA, F. C. et al. *Dicionário da Língua de Sinais do Brasil: a Libras em suas mãos*. EDUSP.
   - Brasil. Lei nº 10.436/2002 e Decreto nº 5.626/2005.
