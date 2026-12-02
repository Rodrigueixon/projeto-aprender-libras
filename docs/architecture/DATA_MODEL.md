# Modelo de Dados — Sinaliza (PostgreSQL 16)

- **Versão:** 1.0
- **Data:** 2026-12-01
- **Migrations Versionadas:** `backend/migrations/000001` a `000003`
- **Responsáveis:** `sinaliza-backend-data-engineer`, `sinaliza-software-architect`, `sinaliza-security-privacy-engineer`

---

## 1. Visão Geral (Diagrama Entidade-Relacionamento)

```mermaid
erDiagram
    USERS ||--|| USER_PROFILES : "possui"
    USERS ||--|| USER_ACCESSIBILITY_PREFERENCES : "configura"
    USERS ||--o{ COURSE_ENROLLMENTS : "matricula-se"
    USERS ||--o{ COURSE_INSTRUCTORS : "leciona"
    USERS ||--o{ USER_LESSON_PROGRESS : "progride"
    USERS ||--o{ USER_EXERCISE_ATTEMPTS : "tenta"
    USERS ||--o{ USER_COMPETENCY_MASTERY : "domina"
    USERS ||--o{ USER_REVIEW_ITEMS : "revisa"
    USERS ||--o{ USER_STUDY_DAYS : "estuda"

    COURSES ||--o{ COURSE_ENROLLMENTS : "recebe"
    COURSES ||--o{ COURSE_INSTRUCTORS : "autoriza"
    COURSES ||--o{ UNITS : "organiza"
    COURSES ||--o{ DICTIONARY_ENTRIES : "cataloga"

    UNITS ||--o{ LESSONS : "contem"
    LESSONS ||--o{ EXERCISES : "compoe"
    EXERCISES ||--o{ EXERCISE_OPTIONS : "oferece"

    DICTIONARY_ENTRIES ||--o| LIBRAS_SIGN_METADATA : "detalha_libras"
    DICTIONARY_ENTRIES ||--o{ MEDIA_ASSETS : "demonstra"
    DICTIONARY_ENTRIES ||--o{ USER_REVIEW_ITEMS : "agendado_em"
```

---

## 2. Agrupamento de Tabelas (19 Tabelas — Zero Gamificação Descartada)

| Domínio | Tabelas | Finalidade |
|---|---|---|
| Identidade e Acessibilidade | `users`, `user_profiles`, `user_accessibility_preferences` | Vínculo com `auth_subject_id` (Supabase Auth), papel RBAC (`student`, `instructor`, `admin`), meta pessoal e preferências reais de acessibilidade. |
| Catálogo Multi-Curso | `courses`, `course_instructors`, `course_enrollments`, `units`, `lessons` | Suporte nativo a múltiplos cursos (`language_code`, `level`, `modality`), autorização de instrutores por curso e hierarquia pedagógica. |
| Vocabulário e Extensão Libras | `dictionary_entries`, `libras_sign_metadata`, `media_assets` | Vocabulário genérico por curso + tabela dedicada aos 5 parâmetros fonológicos de Libras (CM, PA, M, O, ENM) + governança de vídeos (crédito, licença e cessão). |
| Exercícios | `exercises`, `exercise_options` | 7 tipos de exercício no banco (`sign_recognition`, `sign_meaning_match`, `parameter_identification`, `communicative_situation`, `non_manual_expression`, `sign_in_context`, `structure_ordering`) com `feedback_explanation` obrigatório. |
| Progresso, Domínio e SRS | `user_lesson_progress`, `user_exercise_attempts`, `user_competency_mastery`, `user_review_items`, `user_study_days` | Persistência real de tentativas, aprovação (`>= min_mastery_percent`), domínio por unidade, algoritmo SM-2 e constância não punitiva. |
| Governança Editorial | `content_publication_history` | Trilha imutável de auditoria do fluxo `rascunho -> em_revisao -> validado -> publicado`. |

---

## 3. Integridade, Índices, Transações e Segurança

- **Integridade Referencial:** todas as chaves estrangeiras possuem `ON DELETE CASCADE` (dados dependentes do usuário ou da hierarquia) ou `ON DELETE SET NULL` (referências opcionais de mídia/autoria). `CHECK` constraints validam enums (`role`, `content_status`, `exercise_type`, `mastery_level`, `default_video_speed`) e intervalos (`min_mastery_percent BETWEEN 50 AND 100`).
- **Índices:** criados em todas as chaves estrangeiras e caminhos críticos de leitura (`idx_courses_status_order`, `idx_dictionary_term_search` GIN em português, `idx_libras_params`, `idx_reviews_user_due`, `idx_attempts_user_created`, `idx_pub_history_entity`).
- **Transações Atômicas (`database.WithTx`):** obrigatórias em provisionamento de usuário, matrícula + desbloqueio inicial, conclusão de lição + desbloqueio + domínio + SRS, submissão de revisão SM-2, criação de curso/dicionário/exercício e transições editoriais com histórico.
- **Consultas 100% Parametrizadas:** todas as queries usam placeholders `$1, $2, ...` via `pgx/v5`.
- **Proteção contra Acesso Indevido e Defesa em Profundidade (RLS Opcional):**
  - O frontend **nunca** conecta ao PostgreSQL de negócio; o serviço Go é o único cliente do banco.
  - Todas as queries de dados do estudante filtram estritamente pelo `user.ID` resolvido a partir do JWT validado.
  - Caso se opte por ativar PostgreSQL RLS adicional como defesa em profundidade em ambientes futuros, a propagação segura de contexto em conexões com pool (`pgxpool`) deve ocorrer **exclusivamente dentro de transações** via `SET LOCAL`:
    ```sql
    SELECT set_config('app.current_user_id', $1::text, true);
    ```
    O parâmetro `is_local = true` garante que a configuração expira automaticamente no `COMMIT` ou `ROLLBACK`, impedindo vazamento de identidade entre requisições que reutilizam a mesma conexão do pool.
- **Política de Backups:** backups automatizados diários (snapshots gerenciados com PITR ou `pg_dump` criptografado), retenção mínima de 14 a 30 dias em armazenamento isolado e validação periódica de restauração em `staging`.
