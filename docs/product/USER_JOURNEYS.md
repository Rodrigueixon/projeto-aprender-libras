# Jornadas de Usuário — Sinaliza

- **Versão:** 1.0
- **Data:** 2026-12-01
- **Coordenação:** `sinaliza-director`
- **Responsáveis:** `sinaliza-product-manager`, `sinaliza-ux-ui-accessibility`

---

## 1. Jornada do Estudante

Foco: autonomia, clareza visual, feedback formativo sem punição e retenção de longo prazo por meio de revisão espaçada.

```mermaid
flowchart TD
    S1["1. Acessar a plataforma (/)"] --> S2["2. Conhecer cursos disponíveis (/courses)"]
    S2 --> S3["3. Criar conta ou entrar (/register ou /login)"]
    S3 --> S4["4. Escolher um curso e matricular-se (/courses/[slug])"]
    S4 --> S5["5. Iniciar aprendizagem na trilha (/learn)"]
    S5 --> S6["6. Selecionar unidade e lição disponível"]
    S6 --> S7["7. Assistir demonstração em vídeo (/lesson/[id])"]
    S7 --> S8["8. Resolver exercício (clique ou teclado 1-4 / Enter)"]
    S8 --> S9["9. Receber feedback linguístico imediato"]
    S9 -->|"Errou"| S10["Reenfileirar exercício no fim da sessão (sem perda de vidas)"]
    S10 --> S7
    S9 -->|"Acertou / Concluiu sessão"| S11["Salvar progresso, desbloquear próxima lição e agendar SRS"]
    S11 --> S12["10. Revisar conteúdos vencidos (/review) e consultar (/dictionary)"]
    S12 --> S13["11. Acompanhar domínio adquirido (/progress)"]
```

### Detalhamento das Etapas e Necessidades de UX/Acessibilidade
1. **Acessar a plataforma (`/`):** visão clara e direta do propósito educacional do Sinaliza, sem poluição visual ou demonstrações falsas.
2. **Conhecer os cursos disponíveis (`/courses` e `/courses/[slug]`):** ver idioma/modalidade, nível, ementa das unidades e carga estimada antes mesmo de criar conta.
3. **Criar uma conta ou entrar (`/register`, `/login`):** formulário enxuto (nome, e-mail, senha >= 8 caracteres, aceite de Termos e Política de Privacidade), com validação imediata e feedback claro de erro.
4. **Escolher um curso:** inscrição em um clique; primeira lição da Unidade 1 imediatamente disponível.
5. **Iniciar a aprendizagem (`/learn`):** tela limpa com cartão objetivo de "Continuar de onde parou", aviso discreto caso existam revisões vencidas e mapa estruturado de unidades e lições.
6. **Estudar unidades e lições:** visualizar objetivos pedagógicos da unidade e status de cada lição (`Disponível`, `Em andamento`, `Concluída`, `Bloqueada`).
7. **Assistir demonstrações (`/lesson/[id]`):** vídeo real em destaque (mãos, torso e rosto visíveis), loop contínuo, controle de velocidade (`0.5x`, `0.75x`, `1.0x`), troca de ângulo quando existir e pausa via tecla `Espaço`.
8. **Resolver exercícios:** formatos variados (reconhecimento, associação visual, parâmetros fonológicos, ordem sintática, compreensão contextual), operáveis por mouse, toque ou teclado (`1`–`4` e `Enter`).
9. **Receber feedback:** retorno imediato sem dependência de áudio (ícone + cor contrastada + explicação linguística). Em caso de erro, o exercício retorna ao fim da sessão sem punição de vidas.
10. **Revisar conteúdos (`/review` e `/dictionary`):** praticar sinais com revisão espaçada vencida e consultar qualquer sinal validado no dicionário visual com seus 5 parâmetros.
11. **Acompanhar o domínio adquirido (`/progress` e `/profile`):** consultar unidades concluídas, contagem de sinais dominados vs. em aprendizagem, taxa de acerto recente e ajustar preferências persistidas de acessibilidade.

---

## 2. Jornada do Instrutor

Foco: autoria estruturada, governança de direitos de mídia e rigor linguístico antes de disponibilizar qualquer material aos estudantes.

```mermaid
flowchart TD
    I1["1. Entrar na plataforma (/login)"] --> I2["2. Acessar cursos autorizados (/studio)"]
    I2 --> I3["3. Criar ou editar curso (/studio/courses/[id])"]
    I3 --> I4["4. Organizar unidades e objetivos pedagógicos"]
    I4 --> I5["5. Criar lições (standard, review, checkpoint)"]
    I5 --> I6["6. Adicionar vídeos e mídias (/studio/media) com crédito e licença"]
    I6 --> I7["7. Cadastrar sinais (5 parâmetros) e criar exercícios com feedback"]
    I7 --> I8["8. Revisar conteúdo em modo rascunho (draft)"]
    I8 --> I9{"9. Necessita validação especializada?"}
    I9 -->|"Sim (padrão para Libras)"| I10["Enviar para validação (in_review)"]
    I10 --> I11["Aprovação linguística / administrativa (validated)"]
    I9 -->|"Conteúdo já validado"| I11
    I11 --> I12["10. Publicar material (is_published = true)"]
```

### Detalhamento Operacional
- O instrutor acessa exclusivamente os cursos aos quais está vinculado (ou criados por ele conforme permissão atribuída pelo administrador).
- Todo upload de vídeo exige preenchimento obrigatório de: ângulo, crédito do sinalizador, tipo de licença e referência ao termo de cessão de imagem.
- Todo exercício exige `feedback_explanation` pedagógico obrigatório nas alternativas e definição explícita de `show_gloss_hint` (padrão `false` em reconhecimento).
- Conteúdos de Libras nascem em `draft` e não ficam visíveis aos estudantes até passarem para `validated` e `is_published = true`.

---

## 3. Jornada Administrativa

Foco: segurança, controle de permissões, qualidade de publicação e rastreabilidade de ações críticas.

```mermaid
flowchart TD
    A1["1. Entrar como Administrador (/login)"] --> A2["2. Acessar painel administrativo (/admin)"]
    A2 --> A3["Gerenciar contas e permissões (/admin/users)"]
    A2 --> A4["Gerenciar cursos e instrutores autorizados (/admin/courses)"]
    A2 --> A5["Moderar conteúdos pendentes de validação (/admin/validation)"]
    A2 --> A6["Consultar registros administrativos (/admin/audit)"]
    A5 --> A7{"Conteúdo atende rigor linguístico e legal?"}
    A7 -->|"Sim"| A8["Aprovar (validated) e liberar publicação"]
    A7 -->|"Não"| A9["Devolver para revisão com parecer objetivo (draft)"]
```

### Detalhamento Operacional
1. **Gerenciar contas e permissões:** listar contas, alterar papel (`student`, `instructor`, `admin`) e ativar/desativar contas com registro de auditoria.
2. **Gerenciar cursos e instrutores:** criar cursos oficiais, arquivar cursos obsoletos e vincular/desvincular quais instrutores têm permissão de edição em cada curso.
3. **Moderar conteúdos pendentes:** fila dedicada de sinais, vídeos e lições em `in_review`, verificando metadados linguísticos, enquadramento do vídeo, crédito do sinalizador e licença antes de aprovar (`validated`) ou devolver (`draft`) com justificativa.
4. **Controlar publicação:** publicar ou despublicar cursos, unidades e lições de forma controlada, impedindo exposição acidental de rascunhos.
5. **Consultar registros administrativos:** histórico imutável de ações críticas (mudança de papel, aprovação/reprovação de conteúdo, publicação/despublicação, remoção de conta), sem expor dados sensíveis desnecessários.
