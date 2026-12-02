# Especificação do Produto — Sinaliza

- **Versão:** 2.0
- **Data:** 2026-12-01
- **Produto:** Sinaliza — Conectando Mundos pelas Mãos
- **Coordenação:** `sinaliza-director`
- **Responsáveis:** `sinaliza-product-manager`, `sinaliza-ux-ui-accessibility`

---

## 1. Propósito e Posicionamento

O **Sinaliza** é uma plataforma educacional visual-first, acessível e enxuta dedicada ao ensino estruturado de línguas e competências comunicativas, **iniciando pela Língua Brasileira de Sinais (Libras)** e arquitetada para suportar **múltiplos cursos** sem perda de foco pedagógico.

Toda tela, componente, fluxo e regra de negócio responde a uma única pergunta:
**Como isso contribui para alguém aprender Libras (e futuros cursos da plataforma) de maneira melhor?**

### Princípios Inegociáveis de Produto
1. Foco absoluto em aprendizagem real e domínio verificável.
2. Interface limpa, direta, visual-first e com identidade própria (sem reproduzir o Duolingo).
3. Zero emojis na interface, nos ícones, nos favicons e na documentação; uso exclusivo de ícones vetoriais funcionais (`lucide-react` e marca SVG própria).
4. Zero gamificação punitiva, cosmética ou competitiva (sem vidas, moedas, loja, rankings, ligas, duelos, mascote ou XP artificial).
5. Zero módulos sociais ou feed comunitário.
6. Acessibilidade nativa com referência **WCAG 2.2 Nível AA** e independência total de áudio.
7. Rigor linguístico absoluto: nenhum sinal inventado; conteúdos definitivos exigem validação por pessoas surdas fluentes e educadores de Libras.
8. Ausência de funcionalidades simuladas ou dados fictícios apresentados como reais.

---

## 2. Perfis de Usuários e Escopo

| Papel (`role`) | Finalidade | Escopo Principal |
|---|---|---|
| **Estudante (`student`)** | Aprender e consolidar domínio em um ou mais cursos | Catálogo de cursos, matrícula, trilha, unidades e lições, player visual de exercícios, dicionário visual de Libras, revisão espaçada (SRS), progresso e perfil/acessibilidade. |
| **Instrutor (`instructor`)** | Criar, organizar e manter conteúdos educacionais nos cursos autorizados | Gestão de cursos autorizados, unidades, lições, exercícios, mídias (com crédito e licença), revisão e submissão para validação/publicação. |
| **Administrador (`admin`)** | Governança da plataforma, permissões, moderação e auditoria | Gestão de usuários e papéis, associação de instrutores a cursos, moderação de conteúdos pendentes de validação, controle final de publicação e consulta de registros administrativos. |

---

## 3. Arquitetura de Informação e Navegação Consolidada

### 3.1 Navegação Principal do Estudante (5 Áreas Centrais)
A navegação principal na barra lateral (desktop) e barra inferior (mobile) fica consolidada estritamente em:

| Rota | Rótulo | Finalidade Educacional |
|---|---|---|
| `/learn` | **Aprender** | Entrada principal do estudante: curso ativo, cartão objetivo da próxima lição recomendada, alerta discreto de revisões pendentes e trilha de unidades/lições. |
| `/dictionary` | **Dicionário** | Consulta rápida ao dicionário visual de Libras com busca por termo/glosa, filtro por categoria e parâmetros fonológicos, vídeo em loop e controle de velocidade. |
| `/review` | **Revisão** | Sessões de revisão espaçada (SRS) priorizando sinais com intervalo expirado ou maior taxa de erro para consolidação de memória de longo prazo. |
| `/progress` | **Progresso** | Painel objetivo de domínio: progresso por curso e unidade, sinais dominados vs. em aprendizagem, taxa de acerto recente e dias ativos (sem XP cosmético). |
| `/profile` | **Perfil** | Dados da conta, meta pessoal não punitiva, preferências persistidas de acessibilidade (alto contraste, movimento reduzido, legendas de glosa, velocidade padrão, vibração háptica) e direitos LGPD. |

### 3.2 Rotas Complementares (Descoberta, Execução, Gestão e Legal)

| Grupo | Rota | Acesso | Finalidade |
|---|---|---|---|
| Público / Descoberta | `/` | Público | Página inicial limpa apresentando a proposta educacional e acesso direto ao catálogo e login. |
| Público / Catálogo | `/courses` | Público / Auth | Catálogo multi-curso com filtros por idioma/nível e visão clara de ementa. |
| Público / Catálogo | `/courses/[slug]` | Público / Auth | Detalhes do curso (objetivos, unidades, carga estimada) e ação de matrícula/inscrição. |
| Autenticação | `/login`, `/register` | Público | Acesso e criação de conta reais via Supabase Auth + perfil no backend Go. |
| Legal | `/terms`, `/privacy` | Público | Termos de Uso e Política de Privacidade reais (LGPD). |
| Execução de Lição | `/lesson/[id]` | `student`+ | Player imersivo sem distrações laterais, vídeo real em destaque e feedback pedagógico. |
| Estúdio do Instrutor | `/studio`, `/studio/courses/[id]`, `/studio/vocabulary`, `/studio/media` | `instructor`, `admin` | Criação e edição de cursos autorizados, unidades, lições, exercícios, vocabulário, upload de mídias e envio para validação. |
| Painel Administrativo | `/admin`, `/admin/users`, `/admin/courses`, `/admin/validation`, `/admin/audit` | `admin` | Gestão de contas e papéis, atribuição de instrutores, moderação de conteúdos pendentes, controle de publicação e consulta de logs administrativos. |

---

## 4. Política de Remoção e Análise de Impacto

Nenhum item abaixo será removido de forma destrutiva sem checagem prévia de rotas, imports, tipos e dependências. O plano abaixo mapeia exatamente o impacto de cada remoção para a fase de implementação:

| Item a Remover | Arquivos / Locais Afetados | Dependências e Impacto | Ação Planejada |
|---|---|---|---|
| **Vidas limitantes** | `src/components/common/LivesIndicator.tsx`, `TopStats.tsx`, `LessonPlayerClient.tsx`, `dashboard/page.tsx`, `profile/page.tsx`, `page.tsx`, `userData.ts`, `gamification.types.ts`, `database.types.ts` | Referenciado em `TopStats` e no header de `LessonPlayerClient`. Zero dependência no novo banco PostgreSQL. | Remover componente `LivesIndicator`, estado `currentLives` e campos `lives`/`maxLives`. Erros passam a reenfileirar questões sem bloqueio punitivo. |
| **Moedas e Loja** | `userData.ts` (`coins`, `streakFreezeCount`), `gamification.types.ts`, `database.types.ts`, `docs/PLANEJAMENTO...` | Sem rota `/shop` implementada no código; apenas campos de tipo/mock. | Não criar no PostgreSQL/Go; remover campos dos tipos frontend na fase de integração. |
| **Rankings, Ligas e Duelos** | Apenas documentação legada (`docs/PLANEJAMENTO...`, política RLS em `docs/ARQUITETURA...`) | Zero impacto no código `src/`. | Mantidos fora da arquitetura definitiva e do banco. |
| **Mascote Tico** | `Sidebar.tsx` (card inferior), `LessonNode.tsx` (balão flutuante), `dashboard/page.tsx`, `page.tsx`, `README.md`, `DESIGN_SYSTEM_E_UI_UX.md` | Apenas elementos visuais/decorativos sem estado de negócio. | Remover blocos visuais do mascote e atualizar `README.md` e `DESIGN_SYSTEM_E_UI_UX.md`. |
| **XP cosmético e Níveis artificiais** | `src/components/common/XpIndicator.tsx`, `TopStats.tsx`, `LessonPlayerClient.tsx`, `LessonNode.tsx`, `LessonCard.tsx`, `dashboard/page.tsx`, `progress/page.tsx`, `profile/page.tsx`, `curriculum.types.ts`, `gamification.types.ts` | Exibido em cards e header. Substituído por percentual de conclusão, sinais dominados e revisões pendentes. | Remover `XpIndicator` e campos `xp`/`xpReward`/`level`; exibir métricas reais de domínio. |
| **Conquistas sem finalidade pedagógica** | `src/app/achievements/page.tsx`, `Sidebar.tsx` (item de menu), `dashboard/page.tsx`, `userData.ts`, `gamification.types.ts` | Rota `/achievements` linkada apenas na `Sidebar`. | Remover item da `Sidebar` e a rota `/achievements`; marcos reais de conclusão ficam em `/progress`. |
| **Tutor de IA Gemini** | `.env.example` (`GEMINI_API_KEY`) e documentação legada | Zero uso no código `src/`. | Remover `GEMINI_API_KEY` do `.env.example` e manter fora do escopo. |
| **Dashboard duplicado** | `src/app/dashboard/page.tsx`, `Sidebar.tsx` (item "Painel") | Conteúdo 100% redundante com `/learn` (próxima lição + unidades) e `/progress` (métricas). | Consolidar continuidade em `/learn` e métricas em `/progress`; redirecionar `/dashboard` -> `/learn` durante transição e remover depois. |
| **Indicadores desnecessários** | `src/components/common/TopStats.tsx`, `src/components/common/StreakIndicator.tsx` | Usado em `AppShell.tsx`. | Substituir `TopStats` por cabeçalho enxuto com seletor de curso ativo, atalho de revisão pendente e perfil do estudante. |
| **Emojis em toda a UI e docs** | 15 arquivos em `src/` (incluindo favicon em `layout.tsx`) e `README.md` | Sem impacto funcional; exige substituição por ícones `lucide-react` e marca SVG própria. | Substituir 100% dos emojis na fase de revisão do Design System/Frontend. |
| **Componentes e código não utilizados** | `src/features/curriculum/components/LessonCard.tsx`, imports órfãos em 10 arquivos, prop `asChild` sem efeito em `button.tsx`, `src/services/mock/*`, `src/types/database.types.ts` | `LessonCard` não tem nenhum import; mocks serão removidos conforme cada tela conectar à API Go. | Remover `LessonCard` e imports mortos; remover mocks somente após substituição real por `src/services/api/`. |

---

## 5. Diretrizes de Experiência Visual e Acessibilidade

- **Identidade visual própria:** paleta sóbria de alto contraste (contraste >= 4.5:1 texto, >= 3:1 componentes e foco), tipografia altamente legível e marca gráfica própria em SVG (sem copiar Duolingo).
- **Visual-First:** o player de vídeo em Libras é o centro da tela de lição e do dicionário, sem distrações laterais e sem animações contínuas (`animate-bounce`/`animate-pulse`) que compitam com o movimento das mãos e expressões faciais.
- **Zero dependência de áudio:** todos os estados (acerto, erro, carregamento, bloqueio, conclusão) comunicados por ícone funcional + cor contrastada + texto objetivo.
- **Navegação 100% por teclado:** atalhos `1`–`4`, `Enter`, `Espaço` (play/pause do vídeo), `Esc` (sair com confirmação) e foco visível nítido em todos os elementos interativos.
