# ADR-002 — Autenticação, Autorização (RBAC), Sessões e Privacidade (LGPD)

- **Status:** Aprovado (com pendência de negócio sobre menores de idade registrada)
- **Data:** 2026-12-01
- **Responsáveis:** `sinaliza-security-privacy-engineer`, `sinaliza-software-architect`, `sinaliza-backend-data-engineer`

---

## 1. Contexto

Atualmente o repositório possui telas de login e cadastro simuladas (`setTimeout`) e nenhum controle real de sessão ou autorização. A documentação anterior previa `@supabase/ssr` e leitura pública de `profiles` para rankings sociais — modelo incompatível com a nova arquitetura em Go + PostgreSQL e com os princípios de privacidade do Sinaliza (não é rede social).

## 2. Decisão

Centralizar toda a autenticação, autorização e auditoria de privacidade no backend **Go**, seguindo segurança por padrão:

1. **Armazenamento de Senhas:**
   - Hash com **Argon2id** (`golang.org/x/crypto/argon2`) com salt aleatório criptográfico por usuário e parâmetros seguros de memória/tempo.
   - Validação de força mínima (mínimo de 8 caracteres) no cliente e no servidor.

2. **Gestão de Sessões e Tokens:**
   - **Access Token (JWT HS256/EdDSA):** vida curta (15 minutos), contendo apenas `sub` (user ID), `role` e `exp`.
   - **Refresh Token:** token opaco criptograficamente aleatório, armazenado em hash SHA-256 na tabela `refresh_tokens` no PostgreSQL, com **rotação obrigatória** a cada renovação e revogação em cadeia em caso de reutilização suspeita.
   - **Transporte seguro:** entrega preferencial via cookies `HttpOnly`, `Secure` (em produção), `SameSite=Lax`, mitigando exposição de credenciais via XSS. Suporte a `Authorization: Bearer` opcional apenas para clientes/testes de API.
   - **Logout real:** revoga o refresh token no banco e limpa os cookies.

3. **Autorização (RBAC) e Isolamento de Dados:**
   - Papéis estritos na tabela `users`: `student` (padrão), `instructor` e `admin`.
   - Middleware Go valida sessão e papel em todas as rotas protegidas.
   - **Regra de isolamento estrito:** todo endpoint de perfil, progresso, tentativas e revisão filtra obrigatoriamente pelo `user_id` autenticado no contexto da requisição. Nenhum estudante pode ler ou alterar dados de outro estudante (corrigindo a falha de privacidade da documentação anterior).
   - Endpoints de gestão de conteúdo (`/api/v1/admin/...`) exigem estritamente papel `instructor` ou `admin`.

4. **Proteção de Endpoints e Cabeçalhos:**
   - Rate limiting nos endpoints sensíveis (`/api/v1/auth/login`, `/api/v1/auth/register`, `/api/v1/auth/refresh`).
   - Mensagens genéricas em falhas de login para evitar enumeração de e-mails.
   - CORS explícito por lista de origens permitidas via variável de ambiente (`CORS_ALLOWED_ORIGINS`), nunca `*` com credenciais.
   - Cabeçalhos de segurança HTTP (`X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: strict-origin-when-cross-origin`, `CSP` no frontend).

5. **Conformidade LGPD (Lei nº 13.709/2018):**
   - **Minimização:** coletar apenas nome de exibição, e-mail e senha no cadastro. Sem coleta desnecessária de CPF, telefone ou dados sensíveis.
   - **Direitos do titular previstos desde o MVP:** endpoints para visualização/atualização de perfil, exportação básica de dados pessoais e exclusão de conta com remoção em cascata (`DELETE /api/v1/me`).
   - **Termos e Política de Privacidade:** registrar `accepted_terms_at` e versão aceita no cadastro; criar páginas reais de Termos de Uso e Política de Privacidade antes do lançamento.
   - **Câmera:** qualquer recurso futuro de webcam permanece bloqueado por padrão até parecer específico de privacidade, consentimento explícito e garantia de retenção zero.
   - **Menores de idade (Art. 14 da LGPD):** decisão de negócio pendente sobre admitir ou não menores de 18 anos. Enquanto não definida, o modelo prevê campo opcional de controle etário/consentimento e o cadastro inicial assume público maior de 18 anos com aviso explícito nos Termos.

## 3. Consequências

- Elimina dependência de autenticação externa (Supabase Auth) e resolve definitivamente a segurança de sessão independente do modo de hospedagem do frontend Next.js.
- Exige testes automatizados de casos negativos (acesso sem token, token expirado, tentativa de acesso cruzado entre estudantes e escalação de privilégio para `/admin`).
