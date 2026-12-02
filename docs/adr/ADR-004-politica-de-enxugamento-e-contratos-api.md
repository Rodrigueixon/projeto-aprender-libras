# ADR-004 — Política de Enxugamento e Padrões da REST API v1 (OpenAPI 3.1)

- **Status:** Aprovado
- **Data:** 2026-12-01
- **Responsáveis:** `sinaliza-director`, `sinaliza-product-manager`, `sinaliza-software-architect`, `sinaliza-qa-engineer`

---

## 1. Contexto

A auditoria inicial classificou funcionalidades existentes em A (Essencial), B (Complementar), C (Desnecessária) e D (Investigação). Ao inaugurar o backend em Go e a REST API versionada, é essencial impedir que mecânicas descartadas contaminem os contratos da API ou o banco de dados.

## 2. Decisão

### 2.1 Enxugamento Aplicado ao Domínio e à API
Os seguintes conceitos **não existirão** na REST API v1 nem no banco PostgreSQL:
- Vidas / corações limitantes e regeneração temporal.
- Moedas virtuais, gemas, loja e itens cosméticos.
- Mascote ("Tico") ou textos promocionais com emojis.
- Rankings, ligas competitivas, duelos ou perfis públicos sociais.
- XP inflacionado, níveis cosméticos e conquistas gamificadas desconectadas de domínio real.
- Assistente IA / Gemini.
- Reconhecimento por câmera (adiado e bloqueado até avaliação pedagógica e de privacidade específica).

Em substituição, a API expõe métricas pedagógicas reais:
- Progresso por curso, unidade e lição (`completed_lessons`, `total_lessons`, `best_score_percent`).
- Domínio de vocabulário (`mastered_count`, `learning_count`, `due_reviews_count`).
- Constância de estudo não punitiva (`study_days` recentes e cumprimento de meta pessoal).

### 2.2 Padrões da REST API v1 e OpenAPI 3.1
1. **Versionamento:** todos os endpoints sob `/api/v1/...`.
2. **Contrato como fonte de verdade:** `backend/api/openapi.yaml` (OpenAPI 3.1.0) mantido atualizado antes ou junto com cada handler; geração/validação de tipos TypeScript no frontend a partir desse contrato na fase de integração.
3. **Formato de Resposta:**
   - JSON em `snake_case` consistente com o contrato OpenAPI.
   - Coleções paginadas retornam `{ "items": [...], "pagination": { "page": 1, "page_size": 20, "total": 42 } }`.
4. **Tratamento de Erros (RFC 7807 — `application/problem+json`):**
   ```json
   {
     "type": "https://sinaliza.edu/errors/validation",
     "title": "Dados de entrada inválidos",
     "status": 400,
     "detail": "Um ou mais campos não atendem às regras de validação.",
     "request_id": "req_01J...",
     "errors": [
       { "field": "email", "message": "E-mail inválido" }
     ]
   }
   ```
5. **Saúde e Observabilidade:**
   - `GET /api/v1/health`: status da API e conectividade com PostgreSQL.
   - Logging estruturado em JSON via `log/slog` (stdlib Go) com `request_id`, método, rota, status e duração, sem logar senhas, tokens ou dados pessoais sensíveis.
6. **Segurança na Validação de Respostas:**
   - `GET /api/v1/lessons/{lessonId}` **nunca** retorna `is_correct` nas alternativas nem exibe `gloss` quando `show_gloss_hint = false`, evitando entrega da resposta no payload da questão.
   - A validação de resposta ocorre no servidor (`POST /api/v1/lessons/{lessonId}/attempts`) ou na submissão final, retornando `is_correct`, a opção correta e `feedback_explanation`.

## 3. Consequências

- API previsível, enxuta, testável e segura contra manipulação client-side de progresso ou respostas.
- Fronteira limpa para o frontend Next.js migrar gradualmente de `src/services/mock/` para `src/services/api/` sem reescrita destrutiva.
