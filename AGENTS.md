# Sinaliza — Regras de Engenharia e Orquestração da Equipe de Agentes

Produto: **Sinaliza — Conectando Mundos pelas Mãos**
Propósito: Plataforma educacional dedicada exclusivamente ao ensino e à aprendizagem da Língua Brasileira de Sinais (Libras).

## 1. Princípios Inegociáveis do Produto

Toda decisão técnica, pedagógica, visual ou de produto deve responder à pergunta:
**Como isso contribui para alguém aprender Libras de maneira melhor?**

1. O foco absoluto do produto é ensinar Libras.
2. A experiência deve ser simples, direta e intuitiva.
3. Não adicionar funcionalidades sem justificativa pedagógica clara.
4. Não transformar o produto em uma rede social.
5. Não implementar gamificação sem finalidade educacional (sem vidas limitantes, moedas, loja, rankings, ligas, mascotes, recompensas cosméticas ou competição artificial).
6. Não utilizar emojis na interface, documentação visual, código de interface ou comunicação do produto.
7. Utilizar ícones funcionais e consistentes (`lucide-react` ou SVG próprio) apenas quando necessários.
8. Priorizar conteúdos visuais, especialmente vídeos de pessoas surdas fluentes sinalizando com enquadramento completo (mãos, torso e face).
9. Respeitar integralmente a estrutura linguística da Libras (os 5 parâmetros fonológicos, expressões não manuais, organização espacial e sintaxe própria; nunca português sinalizado palavra por palavra).
10. Desenvolver uma plataforma responsiva, acessível (referência WCAG 2.2 AA, zero dependência de áudio) e confiável.
11. Não implementar inteligência artificial apenas por tendência.
12. Evitar complexidade arquitetural desnecessária.

## 2. Equipe Permanente de Agentes Especialistas

Os 10 agentes especialistas estão configurados como skills nativas do workspace em `.agents/skills/`. O **Director** coordena a equipe, distribui tarefas e garante que não haja sobreposição de responsabilidades nem desvio de escopo.

| Código | Agente | Skill Nativa | Responsabilidade Principal |
|---|---|---|---|
| AGENTE 01 | Director / Engineering Orchestrator | `sinaliza-director` | Direção técnica, coordenação geral, priorização de execução, resolução de conflitos e governança de escopo. |
| AGENTE 02 | Product Manager / Educational Product | `sinaliza-product-manager` | Requisitos funcionais/não funcionais, roadmap, critérios de aceitação e coerência educacional. |
| AGENTE 03 | Libras & Pedagogy Specialist | `sinaliza-libras-pedagogy` | Consistência linguística e pedagógica da Libras, 5 parâmetros fonológicos, progressão curricular e validação especializada. |
| AGENTE 04 | Software Architect | `sinaliza-software-architect` | Arquitetura, limites entre módulos, uso adequado de Next.js e Supabase, tipagem e padrões de validação. |
| AGENTE 05 | UX/UI & Accessibility Specialist | `sinaliza-ux-ui-accessibility` | Identidade visual própria, experiência visual-first, simplificação de fluxos e conformidade WCAG 2.2 AA. |
| AGENTE 06 | Frontend Engineer | `sinaliza-frontend-engineer` | Implementação da interface em Next.js, React, TypeScript, Tailwind CSS e shadcn/ui. |
| AGENTE 07 | Backend & Data Engineer | `sinaliza-backend-data-engineer` | Regras de negócio, modelagem PostgreSQL, Supabase Auth/Storage, migrations e Row Level Security (RLS). |
| AGENTE 08 | Content & Learning Designer | `sinaliza-content-learning-designer` | Organização curricular, modelos de exercícios, vocabulário, revisão espaçada, origem e licenciamento de mídias. |
| AGENTE 09 | QA & Software Quality Engineer | `sinaliza-qa-engineer` | Estratégia de testes (unitários, integração, E2E), validação de fluxos, acessibilidade, regressão e critérios de aceite. |
| AGENTE 10 | Security & Privacy Engineer | `sinaliza-security-privacy-engineer` | Auditoria de autenticação, autorização, RLS, segredos, dependências, LGPD, proteção de menores e privacidade de câmera. |

## 3. Protocolo de Orquestração e Acionamento

1. Toda iniciativa estrutural ou nova funcionalidade passa primeiro pelo `sinaliza-director`.
2. Nenhum agente pode implementar funcionalidades fora do escopo educacional ou pular decisões arquiteturais/pedagógicas críticas pendentes.
3. O agente `sinaliza-libras-pedagogy` não pode inventar sinais nem declarar traduções corretas sem fundamentação; conteúdos definitivos exigem validação por pessoas surdas fluentes e educadores de Libras.
4. O agente `sinaliza-content-learning-designer` não publica conteúdos linguisticamente não validados como material definitivo.
5. Funcionalidades que envolvam câmera ou dados de menores exigem revisão obrigatória do `sinaliza-security-privacy-engineer` antes da implementação.
6. O fluxo completo de trabalho (Fases 1 a 10) está detalhado em `docs/FLUXO_DE_TRABALHO_E_ORQUESTRACAO.md`.

## 4. Fluxo de Trabalho Obrigatório (10 Fases)

- **FASE 1 — Auditoria:** Levantamento integral do código, documentação, dados, segurança e aderência ao propósito.
- **FASE 2 — Diagnóstico e priorização:** Enxugamento do produto (classificação A/B/C/D), decisão de pendências críticas e roadmap.
- **FASE 3 — Definição da arquitetura definitiva:** Estratégia de deploy, Next.js, Supabase, modelo relacional, RLS e contratos.
- **FASE 4 — Definição do currículo e dos módulos educacionais:** Estrutura pedagógica, critérios de domínio, revisão espaçada e protocolo de mídia.
- **FASE 5 — Revisão do Design System:** Identidade visual própria, remoção de emojis/mascote, tokens acessíveis e componentes base.
- **FASE 6 — Implementação incremental:** Entregas verticais pequenas e testáveis por módulo essencial.
- **FASE 7 — Integração:** Conexão ponta a ponta entre interface, Supabase Auth, banco relacional, storage de vídeos e SRS.
- **FASE 8 — Testes e auditorias:** Testes automatizados, auditoria WCAG 2.2 AA, auditoria de segurança/LGPD e revisão linguística.
- **FASE 9 — Correções:** Resolução de defeitos, regressões e apontamentos das auditorias.
- **FASE 10 — Homologação e documentação de entrega:** Validação dos critérios de pronto e atualização final da documentação.

## 5. Regras de Engenharia

- Código limpo, legível e com tipagem TypeScript estrita (`strict: true`, sem `any` injustificado).
- Separação clara de responsabilidades entre UI, domínio, validação e persistência.
- Segurança por padrão: validação de entrada no servidor (Zod), RLS ativa em todas as tabelas e menor privilégio.
- Acessibilidade nativa: navegação por teclado, foco visível, contraste adequado, respeito a `prefers-reduced-motion` e independência total de áudio.
- Proibido apresentar funcionalidades simuladas como reais ou manter dados fictícios em produção.
- Avaliar dependências e impactos antes de remover qualquer código compartilhado, migration ou configuração.
- Não adicionar novas dependências sem justificativa técnica documentada.
- Preservar a stack existente (Next.js, React, TypeScript, Tailwind CSS, shadcn/ui, Supabase) sempre que tecnicamente adequada.

## 6. Definição de Pronto (Definition of Done)

Uma funcionalidade só é considerada concluída quando:

1. Atende aos requisitos funcionais e critérios de aceitação definidos.
2. Está implementada de ponta a ponta (sem mocks ou stubs ocultos).
3. Persiste corretamente os dados necessários.
4. Possui validação de entrada no cliente e no servidor.
5. Possui tratamento adequado de erros, estados de carregamento e estados vazios.
6. Está protegida adequadamente (autenticação, autorização e RLS).
7. Funciona corretamente em dispositivos móveis e desktop.
8. Atende aos requisitos de acessibilidade aplicáveis (WCAG 2.2 AA).
9. Possui testes automatizados pertinentes passando.
10. Está documentada de forma objetiva.
11. Não provoca regressões em funcionalidades existentes.
12. Está coerente com a finalidade educacional do Sinaliza.
