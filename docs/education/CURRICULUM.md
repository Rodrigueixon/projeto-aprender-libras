# Currículo e Estrutura Educacional — Sinaliza

- **Versão:** 1.0
- **Data:** 2026-12-01
- **Coordenação:** `sinaliza-director`
- **Responsáveis:** `sinaliza-libras-pedagogy`, `sinaliza-content-learning-designer`, `sinaliza-product-manager`

> **DECLARAÇÃO DE RIGOR LINGUÍSTICO:**
> Este documento define a arquitetura curricular e a estrutura inicial do primeiro curso de Libras do Sinaliza. Nenhum vídeo demonstrativo foi produzido ou inventado nesta etapa, e nenhum sinal listado como escopo temático possui validação linguística declarada até que seja gravado e aprovado por pessoas surdas fluentes e educadores de Libras conforme [CONTENT_VALIDATION.md](./CONTENT_VALIDATION.md).

---

## 1. Arquitetura Hierárquica de Cursos (Multi-Curso)

Todo curso cadastrado no Sinaliza segue uma estrutura pedagógica uniforme em três níveis:

### 1.1 Estrutura de Curso
| Campo | Definição |
|---|---|
| **Identificação e Título** | Nome claro, código de idioma/modalidade (`libras`, `visual_spatial`) e slug único. |
| **Nível** | Classificação progressiva (ex.: `A1 — Iniciante`, `A2 — Básico`, `B1 — Intermediário`). |
| **Objetivos Gerais** | O que o estudante será capaz de compreender e comunicar ao concluir o curso. |
| **Descrição** | Ementa objetiva sem promessas irreais ou jargões desnecessários. |
| **Pré-requisitos** | Conhecimentos prévios necessários (ex.: "Nenhum conhecimento prévio" para A1). |
| **Competências Desenvolvidas** | Capacidades comunicativas, receptivas, linguísticas e culturais mensuráveis. |

### 1.2 Estrutura de Unidade
| Campo | Definição |
|---|---|
| **Objetivos de Aprendizagem** | Metas específicas e observáveis que o estudante alcança ao concluir a unidade. |
| **Lições** | Sequência ordenada de 3 a 5 lições curtas + 1 avaliação de consolidação (`checkpoint`). |
| **Vocabulário-Alvo** | Conjunto delimitado de sinais/estruturas trabalhados na unidade (com variações regionais documentadas quando aplicável). |
| **Contextos de Aplicação** | Situações reais de comunicação onde os sinais e estruturas são empregados. |
| **Avaliação** | Avaliação de consolidação da unidade exigindo domínio mínimo (`>= 80%`) para desbloqueio da unidade seguinte. |

### 1.3 Estrutura de Lição
Cada lição segue um roteiro didático fixo de 6 etapas (duração alvo: 4 a 6 minutos):
1. **Introdução:** objetivo claro da lição e contexto comunicativo em que o conteúdo será usado.
2. **Demonstrações Visuais:** vídeos reais de sinalizadores surdos fluentes com enquadramento completo (mãos, torso e face), loop e velocidades `0.5x`, `0.75x` e `1.0x`.
3. **Explicações:** notas curtas sobre os 5 parâmetros fonológicos, expressões não manuais, organização espacial, cultura surda ou variações regionais (quando pertinentes).
4. **Exercícios:** sequência progressiva de atividades interativas (ver [EXERCISE_TYPES.md](./EXERCISE_TYPES.md)) do reconhecimento ao uso em contexto.
5. **Feedback:** retorno visual imediato explicando o porquê do acerto ou erro; erros são reenfileirados ao fim da lição sem punição.
6. **Critérios de Domínio:** conclusão com aproveitamento mínimo de 80% na primeira passagem ou 100% após recuperação na sessão, acionando o agendamento automático de revisão espaçada (SRS).

---

## 2. Eixos Obrigatórios do Conteúdo de Libras

Todo o currículo de Libras do Sinaliza integra transversalmente 11 dimensões:

1. **Configuração de Mão (CM):** discriminação visual precisa das formas de mão.
2. **Ponto de Articulação / Locação (PA):** identificação do local no corpo ou no espaço neutro.
3. **Movimento (M):** trajetória, direção, repetição e ausência/presença de movimento.
4. **Orientação da Palma (O):** direcionamento espacial da palma como traço distintivo.
5. **Expressões Não Manuais (ENM):** marcadores faciais e corporais gramaticais (interrogação, negação, tópico, intensidade) e lexicais.
6. **Vocabulário:** sinais autênticos da Libras, nunca decalques artificiais do português.
7. **Estrutura Gramatical:** ausência de artigos, ordem Tópico-Comentário, concordância verbal direcional e incorporação de negação/numeral.
8. **Organização Espacial:** uso do espaço neutro para referentes, pronomes, apontação e linha do tempo.
9. **Contextualização:** aprendizagem ancorada em situações comunicativas reais.
10. **Cultura e Comunidade Surda:** identidade surda, sinal pessoal (batismo de sinal), etiqueta visual de atenção e contato visual.
11. **Variações Linguísticas e Regionais:** reconhecimento explícito de que sinais podem variar entre regiões do Brasil, evitando apresentar uma única forma regional como "a única correta".

---

## 3. Estrutura Inicial — Curso 1: Libras: Fundamentos de Comunicação

- **Slug:** `libras-fundamentos-a1`
- **Nível:** `A1 — Iniciante`
- **Pré-requisitos:** Nenhum conhecimento prévio de Libras.
- **Descrição:** Curso introdutório estruturado para desenvolver compreensão visual básica, consciência dos cinco parâmetros fonológicos, vocabulário cotidiano essencial, primeiras estruturas gramaticais da Libras e noções fundamentais de cultura surda.
- **Objetivos Gerais:**
  - Compreender a Libras como língua natural espaço-visual autônoma, distinta do português sinalizado.
  - Reconhecer o alfabeto manual e compreender seu uso real (datilologia).
  - Compreender e responder a cumprimentos, apresentações e interações cotidianas simples.
  - Identificar os cinco parâmetros fonológicos e o papel gramatical das expressões não manuais.
  - Compreender enunciados curtos respeitando a organização espacial e sintática da Libras.
- **Competências Desenvolvidas:** percepção visual-espacial; reconhecimento de sinais em contexto; discriminação de parâmetros fonológicos e ENM; respeito à etiqueta comunicativa e à cultura surda.

### Unidade 1 — Percepção Visual, Cultura Surda e Datilologia
- **Objetivos de Aprendizagem:** compreender o papel do contato visual na comunicação em Libras; reconhecer as configurações de mão do alfabeto manual; distinguir quando usar datilologia e quando usar sinais lexicais.
- **Vocabulário-Alvo (a gravar e validar):** configurações do alfabeto manual (A–Z) e noção de soletração rítmica em nomes próprios.
- **Contextos de Aplicação:** chamar a atenção de uma pessoa surda de forma respeitosa; soletrar o próprio nome ou palavras sem sinal estabelecido.
- **Lições:**
  1. `U1-L1`: Como funciona a Libras e Etiqueta Visual (introdução à modalidade espaço-visual e por que Libras não é português sinalizado).
  2. `U1-L2`: Alfabeto Manual — Bloco A até G (contrastes iniciais de CM e orientação).
  3. `U1-L3`: Alfabeto Manual — Bloco H até N (introdução a movimentos distintivos na datilologia).
  4. `U1-L4`: Alfabeto Manual — Bloco O até Z e Uso Real da Datilologia (soletração rítmica de nomes próprios).
  5. `U1-L5`: Avaliação de Consolidação da Unidade 1 (`checkpoint`).

### Unidade 2 — Primeiros Contatos, Cortesia e Identidade Surda
- **Objetivos de Aprendizagem:** reconhecer cumprimentos e expressões de cortesia; compreender perguntas de apresentação pessoal; reconhecer a importância cultural do sinal pessoal (batismo de sinal).
- **Vocabulário-Alvo (a gravar e validar):** saudações cotidianas (chegada, despedida, períodos do dia), expressões de cortesia, pronomes iniciais, apresentação de nome e sinal pessoal, marcações de afirmação/negação/interrogação.
- **Contextos de Aplicação:** primeiro encontro com uma pessoa surda; apresentar-se em ambiente acadêmico, profissional ou cotidiano.
- **Lições:**
  1. `U2-L1`: Cumprimentos e Saudações do Dia (atenção a variações regionais).
  2. `U2-L2`: Cortesia e Interação Inicial (agradecer, pedir licença, desculpar-se, perguntar se está tudo bem com ENM interrogativa).
  3. `U2-L3`: Apresentação Pessoal e Identidade Surda (dizer o nome, perguntar o nome e compreender o conceito de sinal pessoal na comunidade surda).
  4. `U2-L4`: Consciência dos 5 Parâmetros Fonológicos (análise guiada de pares mínimos onde CM, PA, M, O ou ENM alteram o significado).
  5. `U2-L5`: Avaliação de Consolidação da Unidade 2 (`checkpoint`).

### Unidade 3 — Numerais, Quantidades e Organização Temporal no Espaço
- **Objetivos de Aprendizagem:** distinguir numerais cardinais de numerais de quantidade em Libras; compreender referências temporais situadas na linha do tempo espacial; interpretar informações numéricas em contextos cotidianos.
- **Vocabulário-Alvo (a gravar e validar):** numerais de 0 a 10 (cardinais e de quantidade), dias da semana, referências temporais (passado/ontem, presente/hoje, futuro/amanhã), noções básicas de horário.
- **Contextos de Aplicação:** combinar encontros, informar datas, horários e quantidades simples.
- **Lições:**
  1. `U3-L1`: Numerais Cardinais vs. Numerais de Quantidade (0 a 10).
  2. `U3-L2`: Linha do Tempo Espacial em Libras (passado, presente e futuro).
  3. `U3-L3`: Dias da Semana e Rotina Básica em Contexto.
  4. `U3-L4`: Avaliação de Consolidação da Unidade 3 (`checkpoint`).

### Unidade 4 — Cotidiano, Espaço Neutro e Primeiras Estruturas Frasais
- **Objetivos de Aprendizagem:** compreender sinais de família e ambientes cotidianos; identificar referentes no espaço neutro; compreender perguntas abertas e fechadas via ENM; organizar enunciados curtos respeitando a sintaxe da Libras.
- **Vocabulário-Alvo (a gravar e validar):** pessoas e família, lugares cotidianos, verbos frequentes do dia a dia (incluindo exemplos de concordância direcional e negação incorporada).
- **Contextos de Aplicação:** descrever família, rotina, moradia e responder a microdiálogos simples.
- **Lições:**
  1. `U4-L1`: Pessoas, Família e Apontação no Espaço Neutro.
  2. `U4-L2`: Lugares e Ações do Cotidiano (verbo e direção no espaço).
  3. `U4-L3`: Expressões Não Manuais Gramaticais (perguntas sim/não, perguntas abertas e negação).
  4. `U4-L4`: Construção de Sentenças Curtas (ordem Tópico-Comentário sem artigos do português).
  5. `U4-L5`: Avaliação de Consolidação da Unidade 4 (`checkpoint`).

### Unidade 5 — Situações Comunicativas Reais e Variação Linguística (Integração A1)
- **Objetivos de Aprendizagem:** integrar vocabulário, ENM e organização espacial na compreensão de microdiálogos completos; reconhecer exemplos documentados de variação regional em Libras.
- **Contextos de Aplicação:** recepção em escola/universidade, pedido de informação simples, conversa introdutória entre pessoas surdas e ouvintes.
- **Lições:**
  1. `U5-L1`: Compreensão de Microdiálogos de Apresentação e Rotina.
  2. `U5-L2`: Variações Linguísticas e Regionais na Libras (como lidar com sinais diferentes entre regiões com respeito linguístico).
  3. `U5-L3`: Avaliação Final de Consolidação do Nível A1 (`checkpoint`).
