# Requisitos Não Funcionais — Sinaliza

- **Versão:** 2.0
- **Data:** 2026-12-01
- **Coordenação:** `sinaliza-director`
- **Responsáveis:** `sinaliza-product-manager`, `sinaliza-ux-ui-accessibility`, `sinaliza-software-architect`, `sinaliza-security-privacy-engineer`, `sinaliza-qa-engineer`

---

| ID | Categoria | Descrição do Requisito | Critério Objetivo de Verificação |
|---|---|---|---|
| **RNF-01** | Acessibilidade (WCAG 2.2 AA) | Toda a aplicação (estudante, instrutor e admin) deve cumprir WCAG 2.2 Nível AA: contraste mínimo 4.5:1 (texto) e 3:1 (componentes/foco), alvos de toque >= 44x44px, foco visível, semântica HTML válida (sem elementos interativos aninhados), skip link, suporte a `prefers-reduced-motion` e modo alto contraste funcional. | 0 violações críticas ou sérias em auditoria automatizada (`axe-core` / Playwright) + validação manual por teclado em 100% dos fluxos críticos. |
| **RNF-02** | Independência de Áudio | Nenhum aviso, instrução, feedback de acerto/erro ou validação pode depender de som como canal exclusivo ou obrigatório. | 100% das tarefas executáveis com dispositivo mudo; todo estado possui ícone funcional + cor contrastada + texto claro. |
| **RNF-03** | Identidade Visual e Zero Emojis | Interface sóbria, visual-first e com identidade própria (sem estética Duolingo, sem mascote e sem emojis). | 0 emojis em `src/`, `backend/` e `docs/`; 100% dos ícones provenientes de biblioteca vetorial consistente (`lucide-react`) ou SVG próprio. |
| **RNF-04** | Performance Audiovisual e Web | Vídeos curtos de Libras (WebM VP9 / MP4 H.264, < 2 MB) devem iniciar rapidamente via CDN/HTTPS com suporte a `Range Requests`, preload controlado e fallback amigável. | Time to First Frame <= 1,5 s em conexão banda larga padrão; API `/api/v1` com p95 <= 300 ms em consultas de catálogo, trilha e dicionário. |
| **RNF-05** | Responsividade | Experiência consistente e sem perda de funcionalidade de smartphones (360px) a monitores desktop (1920px+). | Validação visual e E2E nos viewports 360x800, 768x1024 e 1440x900 sem overflow horizontal. |
| **RNF-06** | Segurança da Informação | Backend Go como única camada de negócio; frontend proibido de acessar tabelas do banco diretamente; validação JWT via JWKS; RBAC governado pelo PostgreSQL; validação estrita de entrada; rate limiting; CORS explícito; HTTPS/TLS obrigatório; headers HTTP seguros; sem vazamento de `is_correct` na consulta de lições. | Auditoria de segurança aprovada; testes negativos automatizados (`401`, `403`, acesso cruzado bloqueado, upload inválido rejeitado) passando em CI. |
| **RNF-07** | Privacidade e LGPD | Minimização de coleta de dados pessoais, isolamento estrito de perfis entre estudantes, registro de aceite de termos, exportação e exclusão real de conta (`DELETE /api/v1/me`), zero dados sensíveis em logs e bloqueio padrão de câmera até avaliação específica. | Fluxo de exclusão e exportação testado ponta a ponta; páginas reais de Termos de Uso e Política de Privacidade publicadas antes do lançamento. |
| **RNF-08** | Integridade e Ausência de Mocks | Nenhuma funcionalidade simulada ou dado fictício apresentado como real em produção; conteúdo de Libras só é publicado após `validation_status = 'validated'`. | Zero imports de `src/services/mock/` em produção; filtro de validação testado no backend Go. |
| **RNF-09** | Confiabilidade, Logs e Backups | Logs estruturados JSON (`log/slog`) com `X-Request-ID`, endpoint `GET /api/v1/health` monitorável, graceful shutdown e backups diários automatizados do PostgreSQL com teste de restauração. | Healthcheck validado em container; rotina de backup e restauração documentada e testada em `staging`. |
| **RNF-10** | Testabilidade e Manutenibilidade | Tipagem estrita no frontend (`strict: true`), contrato OpenAPI 3.1 como fonte de verdade, código modular em Go (`handler -> service -> repository`) e pipeline de CI obrigatória. | `go vet`, `go test -race ./...`, `tsc --noEmit`, `npm run lint`, testes unitários, integração e E2E passando sem regressões. |
| **RNF-11** | Extensibilidade Multi-Curso | A arquitetura de dados, API e navegação deve permitir cadastrar e operar novos cursos sem alteração de schema nem duplicação de código de trilha/progresso. | Criação e matrícula em um segundo curso de teste validada por teste de integração no backend Go. |
