# Protocolo de Validação de Conteúdo e Governança de Mídias — Sinaliza

- **Versão:** 1.0
- **Data:** 2026-12-01
- **Coordenação:** `sinaliza-director`
- **Responsáveis:** `sinaliza-libras-pedagogy`, `sinaliza-content-learning-designer`, `sinaliza-security-privacy-engineer`

> **PRINCÍPIO INEGOCIÁVEL:**
> Nenhum agente, desenvolvedor ou instrutor pode inventar sinais de Libras, fabricar vídeos demonstrativos ou declarar validação linguística inexistente. Conteúdo não validado **nunca** pode ser exibido como material educacional oficial para estudantes.

---

## 1. Fluxo Obrigatório de Ciclo de Vida do Conteúdo

Todo sinal (`vocabulary_items`), vídeo vinculado e lição percorre obrigatoriamente quatro estados formais:

```mermaid
stateDiagram-v2
    [*] --> rascunho: Instrutor cria sinal/lição
    rascunho --> em_revisao: Submete com mídia, fonte e licença
    em_revisao --> rascunho: Devolvido com parecer técnico/linguístico
    em_revisao --> validado: Aprovado por especialista / validador autorizado
    validado --> publicado: Publicado no catálogo oficial do curso
    publicado --> em_revisao: Correção ou atualização necessária
```

### Regras de Transição (Aplicadas no Backend Go)
1. **`rascunho`:** estado inicial de criação. Visível apenas no estúdio do instrutor (`/studio`) e no painel administrativo (`/admin`).
2. **`rascunho -> em_revisao`:** só é permitida se todos os campos obrigatórios estiverem preenchidos (identificação, significado, contexto, vídeo demonstrativo vinculado, fonte/origem e direitos de uso da mídia).
3. **`em_revisao -> validado`:** exige revisão formal por avaliador autorizado (`admin` ou revisor designado) com registro obrigatório de `validated_by` e `validated_at`, atestando validação linguística qualificada.
4. **`em_revisao -> rascunho`:** devolução obrigatória acompanhada de parecer objetivo descrevendo o ajuste necessário (ex.: enquadramento insuficiente, ENM ausente, falta de nota de variação regional ou erro conceitual).
5. **`validado -> publicado`:** libera o conteúdo para os endpoints públicos e de estudantes (`/api/v1/courses/*`, `/api/v1/lessons/*`, `/api/v1/dictionary`).
6. **Bloqueio de segurança editorial:** o backend Go **bloqueia tecnicamente** a transição direta `rascunho -> publicado` ou `em_revisao -> publicado`. Em ambiente de produção, toda query de estudante filtra estritamente por `content_status = 'publicado'`.

---

## 2. Ficha Obrigatória de Metadados de Todo Sinal Publicado

Todo sinal publicado na plataforma deve possuir os seguintes campos preenchidos e auditáveis:

| Campo | Obrigatoriedade | Descrição |
|---|---|---|
| **Identificação** | Obrigatório | `id` (UUID), `canonical_key` única no curso e `gloss` em caixa alta (ex.: transcrição padronizada). |
| **Significado** | Obrigatório | Tradução contextual em português (`term_pt`), evitando equivalências enganosas palavra por palavra. |
| **Contexto** | Obrigatório | `usage_context`: explicação clara de quando e como o sinal é utilizado em comunicação real. |
| **Parâmetros de Libras** | Obrigatório (quando aplicável) | CM, PA, M, O e ENM preenchidos em `libras_sign_metadata`. |
| **Vídeo Demonstrativo** | Obrigatório | Pelo menos 1 registro em `media_assets` (ângulo frontal, mãos + torso + rosto visíveis, WebM/MP4); ângulo lateral recomendado quando houver profundidade espacial relevante. |
| **Fonte ou Origem** | Obrigatório | `source_reference`: origem pedagógica, instituição produtora, glossário ou referência bibliográfica confiável. |
| **Responsável pela Validação** | Obrigatório antes de `validado` | `validated_by` (nome/identificação do profissional/educador surdo ou equipe de Letras-Libras) e `validated_at` (data/hora). |
| **Informações sobre Variações** | Obrigatório quando aplicável | `regional_notes`: registro explícito de variações regionais ou contextuais conhecidas (ou indicação de que variações regionais podem existir). |
| **Situação de Publicação** | Obrigatório | Estado explícito: `rascunho`, `em_revisao`, `validado` ou `publicado`. |
| **Direitos de Uso da Mídia** | Obrigatório | `license_type` (ex.: `CC-BY-4.0`, `institutional_uesb`), `signaler_credit` (crédito do sinalizador) e `consent_reference` (identificador do termo de cessão de uso de imagem). |

---

## 3. Critérios de Validação Linguística e Técnica

Antes de aprovar a transição `em_revisao -> validado`, o revisor verifica obrigatoriamente:

### 3.1 Checklist Linguístico e Pedagógico
- O sinal representa uso autêntico da Libras (sem traços de português sinalizado)?
- A participação de **pessoas surdas fluentes** e/ou **educadores qualificados de Libras** está documentada na gravação e revisão?
- Os cinco parâmetros (CM, PA, M, O, ENM) descritos correspondem exatamente ao vídeo gravado?
- Expressões não manuais gramaticais estão visíveis e coerentes com o enunciado?
- Variações regionais relevantes foram mencionadas com respeito linguístico?
- Exercícios vinculados ao sinal possuem distratores coerentes, feedback explicativo e não entregam a resposta na pergunta?

### 3.2 Checklist Técnico Audiovisual
- Enquadramento mostra integralmente cintura, torso, mãos (em toda a amplitude do movimento) e rosto?
- Fundo neutro, iluminação uniforme e roupa lisa em contraste com o tom de pele do sinalizador?
- Arquivo codificado em WebM (VP9) e/ou MP4 (H.264), tamanho <= 10 MB (alvo < 2 MB), reprodução limpa em loop e sem dependência de áudio?

### 3.3 Checklist Jurídico e de Privacidade
- Crédito do sinalizador (`signaler_credit`) preenchido corretamente?
- Licença de uso (`license_type`) compatível com distribuição educacional na plataforma?
- Termo de cessão de uso de imagem (`consent_reference`) arquivado institucionalmente?

---

## 4. Transparência sobre Dados de Desenvolvimento

Durante o desenvolvimento técnico do backend Go e da interface Next.js:
- Seeds locais (`backend/seeds/dev_seed.sql`) utilizam exclusivamente registros marcados como `rascunho` com placeholders técnicos explícitos (nunca rotulados como validados ou oficiais).
- O ambiente de produção inicia com catálogo vazio até que o primeiro conjunto real de vídeos gravados e validados por pessoas surdas fluentes e educadores de Libras conclua o fluxo `rascunho -> em_revisao -> validado -> publicado`.
