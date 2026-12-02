# Requisitos Funcionais — Sinaliza

- **Versão:** 2.0 (Alinhada à Arquitetura Next.js + Go + PostgreSQL + OpenAPI)
- **Data:** 2026-12-01
- **Coordenação:** `sinaliza-director`
- **Responsáveis:** `sinaliza-product-manager`, `sinaliza-ux-ui-accessibility`

Cada requisito abaixo possui justificativa educacional explícita e critérios objetivos de aceitação verificáveis pelo `sinaliza-qa-engineer`.

---

## 1. Requisitos do Estudante

### RF-E01 — Catálogo Multi-Curso e Detalhes do Curso
- **Descrição:** Exibir lista de cursos publicados (`/courses`) e página de detalhes (`/courses/[slug]`) com idioma/modalidade, nível, objetivos de aprendizagem, lista de unidades e tempo estimado.
- **Justificativa Educacional:** Permite ao estudante compreender o percurso pedagógico antes de iniciar e viabiliza a expansão futura da plataforma para múltiplos cursos além de Libras.
- **Critérios de Aceitação:**
  - Apenas cursos com `is_published = true` são exibidos.
  - Se o estudante estiver autenticado, o catálogo indica cursos em que já está matriculado e o percentual real de conclusão.

### RF-E02 — Matrícula / Inscrição em Curso
- **Descrição:** Permitir ao estudante autenticado inscrever-se em um ou mais cursos publicados (`POST /api/v1/courses/{courseId}/enroll`).
- **Justificativa Educacional:** Registra o vínculo de aprendizagem por curso e inicializa o desbloqueio da primeira lição sem perder progresso de outros cursos.
- **Critérios de Aceitação:**
  - Operação idempotente (matricular-se novamente não gera erro nem reseta progresso).
  - Desbloqueia automaticamente a primeira lição publicada da Unidade 1 como `available`.

### RF-E03 — Trilha de Aprendizagem (`/learn`)
- **Descrição:** Exibir o curso ativo do estudante, cartão de continuidade (próxima lição recomendada e contagem de revisões pendentes) e as unidades com suas lições e estados (`locked`, `available`, `in_progress`, `completed`).
- **Justificativa Educacional:** Dá clareza sobre a sequência didática, reduz atrito para retomar o estudo e evita saltos prematuros sem pré-requisitos.
- **Critérios de Aceitação:**
  - Estados refletem exclusivamente o banco PostgreSQL via API Go.
  - Lições bloqueadas não podem ser abertas nem via URL direta (`/lesson/[id]` retorna `403` no backend).
  - Trocar de curso ativo atualiza a trilha imediatamente.

### RF-E04 — Player Visual de Lições (`/lesson/[id]`)
- **Descrição:** Reproduzir vídeos reais em formato WebM/MP4 demonstrando o sinal com controles acessíveis de pausa/play (`Espaço`), repetição contínua (loop), velocidade (`0.5x`, `0.75x`, `1.0x`) e troca de ângulo (frontal/lateral quando disponível).
- **Justificativa Educacional:** A compreensão da Libras depende da observação precisa dos 5 parâmetros fonológicos em movimento e em diferentes velocidades.
- **Critérios de Aceitação:**
  - Controles alteram de fato o elemento `<video>` (`playbackRate`, `loop`, `paused`).
  - Funciona integralmente sem áudio.
  - Exibe estado de erro recuperável ("Tentar recarregar vídeo") em falha de rede.

### RF-E05 — Resolução de Exercícios e Feedback Pedagógico
- **Descrição:** Suportar exercícios `sign_to_text`, `sign_to_image`, `text_to_sign`, `parameter_id`, `word_order` e `context_comprehension`, com validação no servidor (`POST /api/v1/lessons/{lessonId}/attempts`), feedback imediato explicativo e reenfileiramento de erros ao fim da sessão (sem vidas limitantes).
- **Justificativa Educacional:** Prática ativa com feedback explicativo corrige equívocos conceituais na hora e consolida a aprendizagem sem punição desestimulante.
- **Critérios de Aceitação:**
  - `GET /api/v1/lessons/{lessonId}` nunca envia `is_correct` nem revela `gloss` quando `show_gloss_hint = false`.
  - Totalmente operável por teclado (`1`–`4`, `Enter`, `Espaço`, `Esc`).
  - Conclusão (`POST /api/v1/lessons/{lessonId}/complete`) exige aproveitamento >= `min_mastery_percent` (padrão 80%) para desbloquear a próxima lição.

### RF-E06 — Dicionário Visual de Libras (`/dictionary`)
- **Descrição:** Permitir busca por termo em português ou glosa e filtros por curso, categoria temática e parâmetros fonológicos (CM/PA), exibindo ficha completa com vídeo real, 5 parâmetros, contexto de uso, notas regionais e crédito do sinalizador.
- **Justificativa Educacional:** Serve como material de referência contínua para consulta autônoma e reforço dos parâmetros fonológicos.
- **Critérios de Aceitação:**
  - Em produção, exibe apenas itens com `validation_status = 'validated'`.
  - Exibe estado vazio claro quando nenhum sinal corresponde à busca.

### RF-E07 — Revisão Espaçada (`/review`)
- **Descrição:** Agendar automaticamente sinais praticados em `user_review_items` (algoritmo SM-2 no backend Go) e oferecer sessões de revisão priorizando sinais vencidos (`GET /api/v1/reviews/due` e `POST /api/v1/reviews/{itemId}/submit`).
- **Justificativa Educacional:** Combate a curva de esquecimento com base em evidência cognitiva, garantindo retenção duradoura de vocabulário e estruturas.
- **Critérios de Aceitação:**
  - Acertos aumentam intervalo e promovem `mastery_level` até `mastered`; erros reduzem intervalo para 1 dia e mantêm o item em `learning`.
  - Estado vazio amigável quando todas as revisões do dia estiverem em dia.

### RF-E08 — Progresso e Domínio Real (`/progress`)
- **Descrição:** Exibir progresso por curso e unidade, total de sinais dominados vs. em aprendizagem, taxa de acerto recente e dias de estudo na semana (sem XP artificial ou rankings).
- **Justificativa Educacional:** Oferece transparência honesta sobre o domínio real adquirido e incentiva constância saudável.
- **Critérios de Aceitação:**
  - Todos os números vêm de `/api/v1/progress/summary` e atualizam imediatamente após concluir lições ou revisões.

### RF-E09 — Perfil, Acessibilidade Persistida e LGPD (`/profile`)
- **Descrição:** Permitir editar nome de exibição, meta pessoal diária (1–20 lições), fuso horário e preferências de acessibilidade (`high_contrast`, `reduced_motion`, `show_gloss_captions`, `default_video_speed`, `haptic_feedback`), além de exportar dados e excluir conta.
- **Justificativa Educacional:** Adapta o ambiente visual às necessidades individuais do estudante e garante conformidade legal (LGPD).
- **Critérios de Aceitação:**
  - Preferências de acessibilidade aplicam efeitos reais na interface e persistem entre recarregamentos e dispositivos.
  - Exclusão de conta (`DELETE /api/v1/me`) remove dados no PostgreSQL e encerra a conta no provedor de identidade.

---

## 2. Requisitos do Instrutor (`/studio`)

### RF-I01 — Gestão de Cursos Autorizados
- **Descrição:** Listar apenas cursos nos quais o instrutor possui vínculo autorizado, permitindo criar rascunhos (se autorizado) e editar título, descrição, nível e ementa.
- **Justificativa Educacional:** Garante autonomia docente com isolamento de responsabilidade por curso.
- **Critérios de Aceitação:**
  - Tentativa de editar curso não autorizado retorna `403 Forbidden`.

### RF-I02 — Gestão de Unidades e Lições
- **Descrição:** Criar, editar e reordenar unidades (com objetivos de aprendizagem e `min_mastery_percent`) e lições (`standard`, `review`, `checkpoint`).
- **Justificativa Educacional:** Permite estruturar a progressão pedagógica de forma coerente e modular.
- **Critérios de Aceitação:**
  - Ordem (`display_order`) validada sem duplicidades dentro do mesmo curso/unidade.

### RF-I03 — Gestão de Vocabulário e Exercícios
- **Descrição:** Cadastrar sinais com os 5 parâmetros fonológicos (`libras_sign_metadata`), contexto de uso e referência bibliográfica; criar exercícios com alternativas e `feedback_explanation` obrigatório.
- **Justificativa Educacional:** Assegura que todo exercício contenha fundamentação linguística e retorno formativo de qualidade.
- **Critérios de Aceitação:**
  - Não permite salvar exercício sem pelo menos uma opção correta e explicação pedagógica.

### RF-I04 — Gestão Segura de Mídias
- **Descrição:** Fazer upload de vídeos (WebM/MP4, até 10 MB) e imagens (WebP/PNG/JPEG, até 2 MB) via URL pré-assinada S3, informando obrigatoriamente ângulo, crédito do sinalizador, licença e referência de cessão de imagem.
- **Justificativa Educacional:** Garante vídeos de qualidade, padronizados e juridicamente regulares.
- **Critérios de Aceitação:**
  - Uploads sem licença ou crédito de sinalizador são rejeitados com `400`/`422`.

### RF-I05 — Revisão, Submissão para Validação e Controle de Publicação
- **Descrição:** Visualizar prévia do conteúdo em rascunho (`draft`), submetê-lo para validação (`in_review`) e publicar apenas itens validados (`validated`) conforme política do curso.
- **Justificativa Educacional:** Impede que sinais não verificados por pessoas surdas fluentes ou educadores cheguem aos estudantes.
- **Critérios de Aceitação:**
  - O backend bloqueia `is_published = true` em lições que dependam de sinais com `validation_status != 'validated'` em produção.

---

## 3. Requisitos do Administrador (`/admin`)

### RF-A01 — Gerenciamento de Usuários e Permissões
- **Descrição:** Listar usuários, consultar status da conta, atribuir/alterar papéis (`student`, `instructor`, `admin`) e ativar/desativar contas.
- **Justificativa Educacional:** Garante governança segura de quem pode criar, validar e publicar materiais educacionais.
- **Critérios de Aceitação:**
  - Apenas `admin` acessa `/api/v1/admin/users/*`; um administrador não pode remover o próprio papel de `admin` se for o último administrador ativo.

### RF-A02 — Gerenciamento de Cursos e Vínculo de Instrutores
- **Descrição:** Criar, editar, publicar/despublicar cursos e associar/desassociar instrutores autorizados a cada curso.
- **Justificativa Educacional:** Organiza a operação multi-curso de forma segura e escalável.
- **Critérios de Aceitação:**
  - Alteração de vínculo de instrutor passa a valer imediatamente nas verificações de autorização do backend Go.

### RF-A03 — Moderação de Conteúdos Submetidos à Validação
- **Descrição:** Consultar fila de conteúdos em `in_review`, aprovar (`validated`) ou devolver para revisão (`draft`) com parecer textual registrado.
- **Justificativa Educacional:** Estabelece controle formal de qualidade linguística e legal antes da publicação.
- **Critérios de Aceitação:**
  - Registra obrigatoriamente `validated_by`, `validated_at` e parecer em caso de devolução.

### RF-A04 — Consulta de Registros Administrativos (Auditoria)
- **Descrição:** Consultar log imutável de ações administrativas (alteração de papel, vínculo de instrutor, validação/reprovação de conteúdo, publicação/despublicação) com filtro por ator, ação e período.
- **Justificativa Educacional:** Garante transparência, rastreabilidade e segurança institucional na curadoria educacional.
- **Critérios de Aceitação:**
  - Registros administrativos são somente leitura via API (não editáveis nem apagáveis por usuários comuns ou instrutores).
