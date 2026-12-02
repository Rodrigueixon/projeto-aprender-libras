# Fluxo de Trabalho e Orquestração da Equipe de Agentes — Sinaliza

Este documento estabelece a estrutura operacional, a forma de acionamento, os limites de responsabilidade e o fluxo de trabalho em 10 fases da equipe permanente de agentes especialistas do projeto **Sinaliza — Conectando Mundos pelas Mãos**.

---

## 1. Ambiente de Desenvolvimento e Formato Nativo Adotado

A configuração foi estruturada no formato nativo suportado pelo ambiente **Antigravity** diretamente na raiz do repositório `projeto-aprender-libras`, sem criar sistemas paralelos:

1. **Orquestração e Regras Globais (`AGENTS.md`):**
   - Carregado automaticamente em todas as sessões no repositório.
   - Define os 12 princípios inegociáveis, o diretório dos 10 agentes, as regras de engenharia, o resumo das 10 fases e a Definição de Pronto.
2. **Especialistas como Skills Nativas (`.agents/skills/sinaliza-*/SKILL.md`):**
   - Descobertos automaticamente pelo mecanismo de carregamento progressivo (*progressive disclosure*).
   - Cada agente possui frontmatter YAML (`name` e `description`) e as 11 seções obrigatórias: Identidade, Especialidade, Missão, Responsabilidades, Conhecimentos Necessários, Limites de Atuação, Regras de Decisão, Entradas Esperadas, Entregáveis, Critérios de Qualidade e Agentes com os Quais Deve Colaborar.

---

## 2. Forma de Acionamento dos Agentes

Os agentes podem ser acionados de três maneiras complementares:

1. **Ativação Automática por Contexto (Skills):**
   - Ao solicitar uma tarefa no domínio de um especialista (por exemplo, revisar políticas RLS ou estruturar uma unidade curricular), o ambiente lê a `description` da skill correspondente em `.agents/skills/` e carrega suas instruções completas.
2. **Acionamento Explícito pelo Usuário:**
   - O usuário pode mencionar diretamente o nome do agente ou da skill no pedido (por exemplo: *"Atue como `sinaliza-software-architect` e elabore o ADR de hospedagem"* ou *"Peça ao `sinaliza-director` para coordenar a Fase 3"*).
3. **Orquestração Multiagente via Subagentes (Coordenado pelo Director):**
   - Para tarefas amplas que exigem trabalho paralelo ou revisões independentes (como auditorias ou implementação + revisão de segurança), o `sinaliza-director` define a ordem de execução e aciona subagentes especializados carregando o respectivo `SKILL.md` como instrução de atuação, consolidando os resultados ao final.

---

## 3. Matriz de Responsabilidades e Limites (Sem Duplicação)

| Agente | Dono de | Nunca faz |
|---|---|---|
| `sinaliza-director` | Orquestração, priorização de fases, governança de escopo, resolução de conflitos | Não aprova validação linguística nem relaxa segurança/LGPD |
| `sinaliza-product-manager` | Requisitos, roadmap, classificação A/B/C/D, critérios de aceitação | Não define SQL/código nem valida gramática de Libras |
| `sinaliza-libras-pedagogy` | Rigor linguístico, 5 parâmetros, progressão pedagógica, revisão de conteúdo | Não inventa sinais nem declara traduções sem fundamentação |
| `sinaliza-software-architect` | Arquitetura, fronteiras de módulos, estratégia Next.js/Supabase, ADRs | Não propõe reescrita total sem evidência nem viola stack sem motivo |
| `sinaliza-ux-ui-accessibility` | Identidade própria, Design System, fluxos visual-first, WCAG 2.2 AA | Não usa emojis, mascotes ou estética do Duolingo |
| `sinaliza-frontend-engineer` | Interface Next.js/React/TS/Tailwind/shadcn, player, formulários, estados | Não altera schema SQL/RLS diretamente nem publica mocks |
| `sinaliza-backend-data-engineer` | PostgreSQL, migrations, Supabase Auth/Storage, RLS, SRS no servidor | Não cria tabelas para gamificação descartada nem apaga dados sem análise |
| `sinaliza-content-learning-designer` | Cursos, lições, modelos de exercício, dicionário, origem e direitos de mídia | Não publica conteúdo sem validação linguística nem mídia sem licença |
| `sinaliza-qa-engineer` | Testes unitários/integração/E2E, acessibilidade, regressão, aceite | Não marca entrega pronta apenas por aparência visual ou mock |
| `sinaliza-security-privacy-engineer` | Auth, autorização, RLS, segredos, dependências, LGPD, menores, câmera | Não libera vulnerabilidades críticas/altas nem câmera sem parecer |

---

## 4. Fluxo de Trabalho em 10 Fases

Nenhuma grande implementação deve ser iniciada enquanto existirem decisões arquiteturais ou pedagógicas críticas pendentes.

```mermaid
flowchart LR
    F1["FASE 1: Auditoria"] --> F2["FASE 2: Diagnóstico e Priorização"]
    F2 --> F3["FASE 3: Arquitetura Definitiva"]
    F3 --> F4["FASE 4: Currículo e Módulos"]
    F4 --> F5["FASE 5: Revisão do Design System"]
    F5 --> F6["FASE 6: Implementação Incremental"]
    F6 --> F7["FASE 7: Integração"]
    F7 --> F8["FASE 8: Testes e Auditorias"]
    F8 --> F9["FASE 9: Correções"]
    F9 --> F10["FASE 10: Homologação e Entrega"]
```

### FASE 1 — Auditoria
- **Líder:** `sinaliza-director`
- **Participantes:** Todos os especialistas (`architect`, `product-manager`, `libras-pedagogy`, `ux-ui-accessibility`, `frontend`, `backend`, `content`, `qa`, `security-privacy`)
- **Entregáveis:** Relatório único de auditoria técnica, pedagógica, de UX, QA e segurança comparando documentação e código real.
- **Critério de conclusão:** 100% do repositório e de `docs/` auditados com evidências de arquivos, bugs, riscos e lacunas registrados, sem alterar funcionalidades do produto.

### FASE 2 — Diagnóstico e Priorização
- **Líder:** `sinaliza-product-manager` e `sinaliza-director`
- **Participantes:** `sinaliza-libras-pedagogy`, `sinaliza-software-architect`, `sinaliza-security-privacy-engineer`
- **Entregáveis:** Inventário de funcionalidades classificado em A/B/C/D, plano de enxugamento com análise de impacto, resolução das decisões pendentes críticas e roadmap priorizado.
- **Critério de conclusão:** Decisões bloqueantes aprovadas pelo responsável pelo projeto (hospedagem/SSR, escopo de enxugamento, política de mídia e política para menores/LGPD).

### FASE 3 — Definição da Arquitetura Definitiva
- **Líder:** `sinaliza-software-architect`
- **Participantes:** `sinaliza-backend-data-engineer`, `sinaliza-frontend-engineer`, `sinaliza-security-privacy-engineer`
- **Entregáveis:** ADRs definitivos (deploy/Next.js, autenticação, modelagem PostgreSQL, RLS, Storage de vídeos, SRS), contrato de tipos e estrutura final de diretórios.
- **Critério de conclusão:** Arquitetura coerente, sem contradições entre configuração de build e estratégia de autenticação/persistência, revisada por Segurança e aprovada pelo Director.

### FASE 4 — Definição do Currículo e dos Módulos Educacionais
- **Líder:** `sinaliza-content-learning-designer` e `sinaliza-libras-pedagogy`
- **Participantes:** `sinaliza-product-manager`, `sinaliza-backend-data-engineer`
- **Entregáveis:** Matriz curricular inicial validada em estrutura, especificação dos tipos de exercício, regras pedagógicas de domínio e revisão espaçada (SRS), protocolo de gravação/validação por pessoas surdas fluentes e controle de direitos de mídia.
- **Critério de conclusão:** Estrutura curricular livre de português sinalizado, com critérios claros de domínio e fluxo explícito de validação linguística antes da publicação.

### FASE 5 — Revisão do Design System
- **Líder:** `sinaliza-ux-ui-accessibility`
- **Participantes:** `sinaliza-frontend-engineer`, `sinaliza-libras-pedagogy`, `sinaliza-product-manager`
- **Entregáveis:** `docs/DESIGN_SYSTEM_E_UI_UX.md` revisado (identidade visual própria sem emojis e sem mascote), tokens WCAG 2.2 AA, especificação do player visual-first e simplificação da navegação.
- **Critério de conclusão:** Design System aprovado, sem dependências de áudio, com checklist WCAG 2.2 AA definido por componente.

### FASE 6 — Implementação Incremental
- **Líder:** `sinaliza-frontend-engineer` e `sinaliza-backend-data-engineer`
- **Participantes:** `sinaliza-software-architect`, `sinaliza-ux-ui-accessibility`, `sinaliza-director`
- **Entregáveis:** Enxugamento controlado dos elementos descartados + implementação vertical módulo a módulo (1. Auth/Perfil e Migrations/RLS; 2. Currículo/Trilha; 3. Player de vídeo real + Exercícios; 4. Progresso real + SRS; 5. Dicionário Visual; 6. Gestão essencial de conteúdo).
- **Critério de conclusão:** Cada módulo entregue atende aos critérios de aceitação, compila sem erros de tipo/lint e possui testes básicos de unidade/integração.

### FASE 7 — Integração
- **Líder:** `sinaliza-software-architect` e `sinaliza-director`
- **Participantes:** `sinaliza-frontend-engineer`, `sinaliza-backend-data-engineer`, `sinaliza-content-learning-designer`
- **Entregáveis:** Fluxos conectados ponta a ponta com Supabase Auth, PostgreSQL (com RLS), Supabase Storage (vídeos reais) e SRS; remoção integral da camada mock de produção.
- **Critério de conclusão:** Todos os 10 módulos funcionam integrados com persistência real e zero funcionalidades simuladas.

### FASE 8 — Testes e Auditorias
- **Líder:** `sinaliza-qa-engineer` e `sinaliza-security-privacy-engineer`
- **Participantes:** `sinaliza-ux-ui-accessibility`, `sinaliza-libras-pedagogy`
- **Entregáveis:** Execução da suíte automatizada (unitários, integração, E2E), auditoria WCAG 2.2 AA, auditoria de segurança/RLS/LGPD e revisão linguística do conteúdo publicado.
- **Critério de conclusão:** Relatório consolidado de conformidade com todos os defeitos e apontamentos classificados por severidade.

### FASE 9 — Correções
- **Líder:** `sinaliza-frontend-engineer` e `sinaliza-backend-data-engineer`
- **Participantes:** `sinaliza-qa-engineer`, `sinaliza-security-privacy-engineer`, `sinaliza-ux-ui-accessibility`
- **Entregáveis:** Correção de todos os bugs críticos/altos, falhas de acessibilidade, apontamentos de segurança e adição de testes de regressão.
- **Critério de conclusão:** Zero vulnerabilidades críticas/altas, zero falhas de acessibilidade bloqueantes e 100% dos testes passando sem regressões.

### FASE 10 — Homologação e Documentação de Entrega
- **Líder:** `sinaliza-director` e `sinaliza-product-manager`
- **Participantes:** `sinaliza-qa-engineer`, `sinaliza-security-privacy-engineer`, `sinaliza-libras-pedagogy`
- **Entregáveis:** Checklist assinado dos 12 critérios da Definição de Pronto, `README.md` e `docs/` atualizados refletindo exatamente o produto real, guia de operação/deploy e registro de validação linguística.
- **Critério de conclusão:** Produto homologado, pronto para uso real com estudantes de Libras e totalmente aderente aos princípios do Sinaliza.
