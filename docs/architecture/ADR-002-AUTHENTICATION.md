# ADR-002 — Estratégia de Autenticação, Autorização e Privacidade

- **Status:** Aprovado
- **Data:** 2026-12-01
- **Responsáveis:** `sinaliza-security-privacy-engineer`, `sinaliza-software-architect`, `sinaliza-backend-data-engineer`, `sinaliza-frontend-engineer`

---

## 1. Contexto

O repositório já possui `@supabase/ssr` e `@supabase/supabase-js` instalados no frontend, mas as telas `/login` e `/register` são simuladas com `setTimeout`. Com a introdução do backend de negócio em **Go**, é necessário decidir se a autenticação será:
- **Opção A:** Gerenciada pelo **Supabase Auth** (apenas identidade), com validação criptográfica de tokens e autorização (RBAC) executadas pelo backend Go.
- **Opção B:** Implementada integralmente do zero pelo backend Go (Argon2id, emissão/rotação de JWT/refresh tokens, recuperação de senha, envio de e-mail transacional e verificação de conta).

---

## 2. Comparativo Técnico Objetivo

| Critério | Opção A: Supabase Auth + Validação no Go | Opção B: Autenticação Própria no Go |
|---|---|---|
| **Custo de manutenção** | **Baixo.** Fluxos críticos (verificação de e-mail, reset de senha, hash de senhas, rotação de refresh token, proteção contra força bruta) já vêm prontos e mantidos pelo GoTrue. | **Alto.** A equipe precisa implementar, manter, auditar e operar e-mail transacional (SMTP/Resend), reset de senha, rotação/revogação de refresh tokens e proteção contra abuso. |
| **Segurança** | **Alta.** Reduz superfície de erro humano em criptografia de sessão e gestão de credenciais, desde que o Go valide assinatura/claims via JWKS e nunca confie em papéis enviados pelo cliente. | **Alta apenas com investimento elevado** de auditoria contínua e cobertura extensiva de casos de borda. |
| **Complexidade** | **Baixa/Média.** O Go precisa apenas de um verificador JWT (JWKS com cache em memória) e sincronização/resolução do `auth_user_id` na tabela `users` local. | **Alta.** Adiciona tabelas de tokens de verificação, reset de senha, fila/integração de e-mail e lógica sensível de segurança no escopo inicial. |
| **Aproveitamento da estrutura existente** | **Alto.** Reaproveita `@supabase/ssr` e `@supabase/supabase-js` já presentes no `package.json`, eliminando retrabalho no frontend. | **Baixo.** Exige remover as bibliotecas já instaladas e reescrever toda a infraestrutura de identidade. |
| **Independência de banco e regras de negócio** | **Preservada.** O frontend usa Supabase **somente** para Auth; nenhuma tabela de negócio existe ou é acessada pelo frontend via Supabase Data API. | **Total**, porém ao custo de atrasar a entrega do núcleo pedagógico de Libras. |

---

## 3. Decisão

Adotar a **Opção A: Supabase Auth exclusivamente como Provedor de Identidade (IdP) + Validação de Tokens e Autorização (RBAC) no Backend Go**, isolada atrás de uma interface `AuthVerifier` em Go para manter baixo acoplamento.

### 3.1 Fluxo de Autenticação e Autorização

```mermaid
sequenceDiagram
    actor User as Estudante / Instrutor
    participant Next as Frontend Next.js
    participant Auth as Supabase Auth (GoTrue)
    participant Go as Backend Go (/api/v1)
    participant PG as PostgreSQL (Negócio)

    User->>Next: Realiza login ou cadastro
    Next->>Auth: signInWithPassword / signUp
    Auth-->>Next: Sessão (Access JWT + Refresh Token em cookies HttpOnly)
    Next->>Go: GET /api/v1/me (Authorization: Bearer <access_token>)
    Go->>Auth: Busca/usa cache JWKS (chave pública)
    Go->>Go: Valida assinatura, exp, iss e aud do JWT
    Go->>PG: Busca (ou provisiona no primeiro acesso) users por auth_subject_id
    PG-->>Go: Retorna user_id interno + role (student|instructor|admin)
    Go-->>Next: Resposta autorizada com dados do usuário
```

### 3.2 Regras Inegociáveis de Segurança
1. **Fronteira estrita do Supabase no Frontend:** o frontend utiliza apenas `supabase.auth.*`. Qualquer uso de `supabase.from(...)` para acessar tabelas de negócio é estritamente proibido.
2. **Validação criptográfica obrigatória no Go:**
   - O middleware `Authenticate` do Go valida assinatura do JWT usando o endpoint **JWKS** do projeto Supabase (com cache e refresh automático em caso de rotação de chave `kid`), verificando obrigatoriamente `exp`, `iss` e `aud`.
   - Nunca aceitar JWT sem assinatura verificada nem usar `decode` sem validação.
3. **RBAC governado pelo PostgreSQL de negócio:**
   - A fonte de verdade para papéis (`student`, `instructor`, `admin`) é a coluna `users.role` no PostgreSQL controlado pelo Go — nunca claims modificáveis pelo cliente.
   - No primeiro acesso autenticado válido (`sub` inédito), o backend Go provisiona automaticamente o registro em `users` com papel `student`, `user_profiles` e `user_accessibility_preferences` dentro de uma transação atômica.
4. **Isolamento de dados de estudantes:**
   - Toda consulta de progresso, tentativas, revisão espaçada e perfil filtra obrigatoriamente pelo `user_id` resolvido no middleware do Go. Nenhum estudante acessa dados de outro estudante.
5. **Baixo acoplamento (Portabilidade):**
   - O backend Go depende da interface `auth.Verifier` (`Verify(ctx, tokenString) (Identity, error)`). Caso no futuro o projeto decida migrar para GoTrue self-hosted, Keycloak ou autenticação própria em Go, apenas a implementação concreta de `Verifier` muda — nenhuma regra de negócio é afetada.
6. **LGPD e Direitos do Titular:**
   - Exclusão de conta (`DELETE /api/v1/me`) remove os dados pessoais no PostgreSQL de negócio e aciona a exclusão do usuário no Supabase Auth via API administrativa chamada **exclusivamente pelo backend Go** (nunca expondo `SUPABASE_SERVICE_ROLE_KEY` ao frontend).
   - **Menores de idade (Art. 14 da LGPD):** o cadastro registra aceite de Termos e Política de Privacidade; a decisão institucional sobre admitir menores de 18 anos e o fluxo de consentimento parental permanece registrada como pendência jurídica/de produto antes da abertura pública.

## 4. Consequências

- **Positivas:** acelera a entrega segura do MVP, aproveita `@supabase/ssr` já instalado, elimina a necessidade de operar infraestrutura de e-mail transacional própria no início e mantém o Go como única autoridade de negócio e RBAC.
- **Trade-offs:** o ambiente de produção depende da disponibilidade do serviço Supabase Auth para emissão/renovação de tokens (mitigado no Go pelo cache local de JWKS durante a validade do token e pela interface `AuthVerifier` que viabiliza futura migração sem reescrita).
