# Priorização de Funcionalidades — Sinaliza

- **Versão:** 1.0
- **Data:** 2026-12-01
- **Coordenação:** `sinaliza-director`
- **Responsáveis:** `sinaliza-product-manager`, `sinaliza-ux-ui-accessibility`

Classificação objetiva de todas as funcionalidades do projeto em **MANTER**, **REMOVER** e **ADIAR**, com justificativa educacional e ordem de execução.

---

## 1. Funcionalidades a MANTER (Construir de Ponta a Ponta)

| Prioridade | Funcionalidade | Módulo | Justificativa Educacional | Fase |
|---|---|---|---|---|
| **P0 (Crítica)** | Autenticação real (Supabase Auth + JWT validado pelo Go) e Perfil com preferências de acessibilidade | M1 / M9 | Garante continuidade individualizada do estudo, adaptação visual/acessível real e proteção LGPD. | Sprint G1–G2 / F1 |
| **P0 (Crítica)** | Catálogo multi-curso (`/courses`, `/courses/[slug]`) e matrícula | M2 | Permite iniciar por Libras mantendo estrutura pronta para novos cursos com objetivos transparentes. | Sprint G3 / F1 |
| **P0 (Crítica)** | Trilha progressiva (`/learn`) com desbloqueio baseado em domínio (>= 80%) | M3 | Organiza a aprendizagem em microetapas sequenciais com pré-requisitos claros. | Sprint G3 / F1 |
| **P0 (Crítica)** | Player de lições (`/lesson/[id]`) com vídeo real em Libras (loop, velocidade, ângulo, teclado) | M4 | Vídeos reais com enquadramento completo são indispensáveis para aprender uma língua espaço-visual. | Sprint G3 / F1 |
| **P0 (Crítica)** | Exercícios interativos (`sign_to_text`, `sign_to_image`, `text_to_sign`, `parameter_id`, `word_order`, `context_comprehension`) + feedback explicativo + reenfileiramento de erros | M5 | Promove prática ativa, consciência dos 5 parâmetros e correção imediata sem punição. | Sprint G3 / F1 |
| **P0 (Crítica)** | Persistência real de progresso e painel de domínio (`/progress`) | M8 | Mostra evolução real em unidades e vocabulário dominado, substituindo métricas artificiais. | Sprint G3 / F1 |
| **P1 (Alta)** | Dicionário visual de Libras (`/dictionary`) com busca e filtros por categoria/parâmetros | M6 | Oferece consulta autônoma de vocabulário validado com vídeos e ficha dos 5 parâmetros. | Sprint G4 / F1 |
| **P1 (Alta)** | Sistema de revisão espaçada (`/review` com SM-2) | M7 | Maximiza retenção de longo prazo priorizando sinais prestes a serem esquecidos. | Sprint G3 / F1 |
| **P1 (Alta)** | Gestão essencial de conteúdo para Instrutores (`/studio`) com upload S3, licença/crédito e submissão para validação | M10 | Viabiliza criação e atualização contínua de cursos, vídeos e exercícios com rigor linguístico e legal. | Sprint G4 / F2 |
| **P1 (Alta)** | Painel administrativo (`/admin`: usuários, papéis, vínculo de instrutores, moderação de validação e logs) | M10 | Garante governança, segurança RBAC e controle de qualidade antes da publicação. | Sprint G4 / F2 |
| **P1 (Alta)** | Acessibilidade WCAG 2.2 AA, páginas legais (`/terms`, `/privacy`) e Landing Page (`/`) limpa | M9 | Inclusão real de pessoas surdas e ouvintes e conformidade legal. | Sprint F1–F2 |

---

## 2. Funcionalidades a REMOVER (Sem Justificativa Educacional)

| Funcionalidade | Justificativa da Remoção | Momento Seguro de Remoção |
|---|---|---|
| **Vidas / Corações limitantes** | Pune o erro em vez de tratá-lo como parte natural da aprendizagem de uma segunda língua. | Nunca criar no Go/PG; remover da UI na Sprint F1. |
| **Moedas, Gemas e Loja Virtual** | Cria economia artificial desconectada do domínio de Libras. | Nunca criar no Go/PG; remover tipos/mocks na Sprint F1. |
| **Rankings, Ligas Competitivas e Duelos** | Estimula competição artificial e exige exposição social de perfis (conflita com foco educacional e privacidade). | Mantidos fora da arquitetura e documentação definitiva. |
| **Mascote Tico** | Elemento puramente decorativo inspirado no Duolingo, sem contribuição pedagógica. | Remover da UI e docs na Sprint F1. |
| **XP cosmético e Níveis artificiais** | Substitui clareza de domínio linguístico por pontuação inflacionada. | Nunca criar no Go/PG; substituir por domínio real na Sprint F1. |
| **Galeria de Conquistas gamificadas (`/achievements`)** | Recompensas cosméticas por XP não medem aprendizagem efetiva. | Remover rota e item da `Sidebar` na Sprint F1. |
| **Tutor de IA Gemini** | Complexidade, custo e risco de alucinação linguística em Libras sem justificativa pedagógica validada. | Remover `GEMINI_API_KEY` do `.env.example` e manter fora do escopo. |
| **Dashboard duplicado (`/dashboard`)** | Redundante com `/learn` (continuidade + trilha) e `/progress` (domínio). | Redirecionar para `/learn` e remover rota na Sprint F1. |
| **Indicadores desnecessários (`TopStats`, `StreakIndicator` punitivo)** | Poluem o cabeçalho com métricas gamificadas. | Substituir por cabeçalho enxuto (curso ativo, revisões pendentes, perfil) na Sprint F1. |
| **Emojis em toda a UI, favicon e documentação** | Quebra consistência visual, acessibilidade e princípio inegociável do produto. | Substituir por ícones `lucide-react` e marca SVG própria na Sprint F1. |
| **Componentes órfãos e mocks (`LessonCard.tsx`, `src/services/mock/*`)** | Código morto e dados simulados que mascaram o estado real do sistema. | Remover `LessonCard` imediatamente na limpeza F1 e remover mocks assim que cada tela conectar à API Go. |

---

## 3. Funcionalidades a ADIAR (Pós-MVP / Dependem de Investigação)

| Funcionalidade | Motivo do Adiamento | Condição para Reavaliação Futura |
|---|---|---|
| **Reconhecimento de sinais por câmera (MediaPipe)** | Exige validação pedagógica (Libras envolve os 5 parâmetros, não apenas CM estática), alta taxa de falso negativo por iluminação/dispositivo e parecer rigoroso de privacidade/LGPD. | Somente após o núcleo de vídeo/exercícios/SRS estar em produção, com estudo piloto de acurácia, alternativa acessível obrigatória e parecer aprovado do `sinaliza-security-privacy-engineer`. |
| **Teste de nivelamento inicial** | Só agrega valor quando houver múltiplos módulos/níveis publicados (A1, A2, B1). | Reavaliar quando o segundo nível de Libras estiver validado. |
| **Modo sala de aula / turmas institucionais** | Expande escopo para gestão escolar (turmas, relatórios docentes), secundário em relação ao núcleo de aprendizagem individual. | Reavaliar após homologação do fluxo Estudante + Instrutor + Admin. |
| **Internacionalização completa da interface (i18n)** | O primeiro público é falante de Português do Brasil aprendendo Libras. | Reavaliar quando forem incluídos cursos em outros idiomas de instrução. |
| **Autenticação social (OAuth Google)** | Cadastro/login por e-mail e senha via Supabase Auth já atende integralmente o MVP com menos superfície de configuração. | Fácil de habilitar posteriormente no Supabase Auth sem alterar o backend Go. |
