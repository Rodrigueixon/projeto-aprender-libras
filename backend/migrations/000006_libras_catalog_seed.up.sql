-- 000006: Catálogo Completo de Cursos de Libras (INES / MEC Libras em Contexto / FENEIS)
-- Seed idempotente com 4 cursos, 11 unidades, 33 lições, 32 sinais com os 5 parâmetros fonológicos e exercícios interativos.

-- ============================================================================
-- 1. CURSOS (4 cursos publicados)
-- ============================================================================
INSERT INTO courses (
    id, slug, title, description, language_code, level, modality,
    prerequisites, objectives, competencies, display_order, content_status
) VALUES
(
    '10000000-0000-4000-8000-000000000001',
    'libras-basico',
    'Libras Básico: Primeiros Passos e Comunicação Cotidiana',
    'Formação inicial em Língua Brasileira de Sinais fundamentada nas diretrizes do INES e do programa Libras em Contexto (MEC). Aborda cultura surda, legislação, os 5 parâmetros fonológicos, datilologia e diálogos essenciais do dia a dia.',
    'libras',
    'Básico',
    'visual_spatial',
    'Nenhum conhecimento prévio necessário. Indicado para iniciantes, familiares, estudantes e profissionais.',
    'Compreender a Libras como língua natural; reconhecer os 5 parâmetros fonológicos; realizar apresentações pessoais, saudações, números, noções de tempo, família e cores.',
    'Comunicação receptiva e expressiva básica; atenção visual; respeito à cultura surda e uso adequado de expressões não manuais.',
    1,
    'publicado'
),
(
    '10000000-0000-4000-8000-000000000002',
    'libras-intermediario',
    'Libras Intermediário: Morfossintaxe, Classificadores e Diálogos',
    'Aprofundamento na estrutura gramatical viso-espacial da Libras. Trabalha ordem frasal Tópico–Comentário, tipos verbais com e sem concordância, uso gramatical das expressões não manuais e classificadores descritivos.',
    'libras',
    'Intermediário',
    'visual_spatial',
    'Recomendado concluir Libras Básico ou dominar os 5 parâmetros, datilologia e vocabulário cotidiano.',
    'Construir enunciados na ordem Tópico–Comentário; distinguir verbos simples, direcionais e espaciais; utilizar referentes no espaço neutro e classificadores.',
    'Competência morfossintática em Libras; estruturação de frases interrogativas, negativas e narrativas curtas no espaço.',
    2,
    'publicado'
),
(
    '10000000-0000-4000-8000-000000000003',
    'libras-avancado',
    'Libras Avançado: Semântica, Variação Linguística e Discurso',
    'Consolidação linguística voltada à análise semântica, variação regional brasileira, registro formal/informal, role-shift (mudança de perspectiva) e fundamentos éticos e técnicos da tradução Libras–Português.',
    'libras',
    'Avançado',
    'visual_spatial',
    'Domínio de morfossintaxe, concordância verbal e classificadores do nível intermediário.',
    'Analisar polissemia e iconicidade; reconhecer variações regionais; empregar role-shift com coesão discursiva e compreender equivalência tradutória.',
    'Fluência discursiva e pragmática; leitura crítica de enunciados sinalizados e noções introdutórias de tradução/interpretação.',
    3,
    'publicado'
),
(
    '10000000-0000-4000-8000-000000000004',
    'libras-educacao-atendimento',
    'Libras Aplicada: Sala de Aula e Atendimento Inclusivo',
    'Curso complementar focado em acolhimento acessível ao público, orientações espaciais, situações de saúde e vocabulário universitário/escolar em parceria com Tradutores e Intérpretes de Libras (TILS).',
    'libras',
    'Complementar',
    'visual_spatial',
    'Recomendado concluir ao menos as Unidades 1 a 3 de Libras Básico.',
    'Realizar primeiro acolhimento acessível em repartições, escolas e universidades; orientar espaços físicos e dialogar no contexto acadêmico.',
    'Atendimento inclusivo; mediação visual em sala de aula; postura colaborativa com estudantes surdos e TILS.',
    4,
    'publicado'
)
ON CONFLICT (id) DO NOTHING;

-- ============================================================================
-- 2. UNIDADES (11 unidades)
-- ============================================================================
INSERT INTO units (
    id, course_id, title, description, learning_objectives, application_contexts,
    display_order, min_mastery_percent, content_status
) VALUES
-- Curso 1: Libras Básico
(
    '20000000-0000-4000-8000-000000000101',
    '10000000-0000-4000-8000-000000000001',
    'Unidade 1: Fundamentos Sociolinguísticos, Cultura Surda e Legislação',
    'Desconstrução de mitos sobre a língua de sinais, compreensão da identidade e cultura surda e marcos legais brasileiros.',
    'Diferenciar língua natural de mímica; aplicar boas práticas de contato visual; conhecer a Lei 10.436/2002 e o Decreto 5.626/2005.',
    'Convivência respeitosa com a comunidade surda e ambientes educacionais/institucionais.',
    1, 75, 'publicado'
),
(
    '20000000-0000-4000-8000-000000000102',
    '10000000-0000-4000-8000-000000000001',
    'Unidade 2: Os 5 Parâmetros Fonológicos e Datilologia',
    'Estrutura mínima dos sinais (CM, PA, M, Or, ENM), pares mínimos e uso funcional do alfabeto manual.',
    'Identificar os 5 parâmetros em qualquer sinal; perceber como a mudança de um parâmetro altera o significado; usar datilologia sem excessos.',
    'Leitura visual de sinais novos e soletração de nomes próprios.',
    2, 80, 'publicado'
),
(
    '20000000-0000-4000-8000-000000000103',
    '10000000-0000-4000-8000-000000000001',
    'Unidade 3: Saudações, Apresentação Pessoal, Números e Tempo',
    'Vocabulário e expressões para iniciar conversas, apresentar-se, informar idade, dias da semana e noções temporais.',
    'Cumprimentar em diferentes horários; informar nome, condição auditiva e moradia; usar marcação temporal básica.',
    'Primeiros encontros, recepção e diálogos cotidianos.',
    3, 80, 'publicado'
),
(
    '20000000-0000-4000-8000-000000000104',
    '10000000-0000-4000-8000-000000000001',
    'Unidade 4: Família, Cores e Revisão Integrada',
    'Sinais de parentesco, cores, adjetivos visuais e consolidação prática de todo o nível básico.',
    'Descrever membros da família e características visuais simples; integrar cumprimentos, tempo e família.',
    'Conversas pessoais, descrição de pessoas e objetos.',
    4, 80, 'publicado'
),
-- Curso 2: Libras Intermediário
(
    '20000000-0000-4000-8000-000000000201',
    '10000000-0000-4000-8000-000000000002',
    'Unidade 1: Sintaxe Visual — Tópico–Comentário e Tipos de Frase',
    'Organização gramatical própria da Libras: topicalização, posição do advérbio temporal e marcação não manual de perguntas e negações.',
    'Estruturar frases sem decalque do português; distinguir interrogativas Q-U e Sim/Não pelas sobrancelhas.',
    'Diálogos cotidianos mais longos e perguntas precisas.',
    1, 80, 'publicado'
),
(
    '20000000-0000-4000-8000-000000000202',
    '10000000-0000-4000-8000-000000000002',
    'Unidade 2: Sistema Verbal e Concordância Espacial',
    'Classificação de verbos em Libras: simples (ancorados no corpo), com concordância (direcionais) e espaciais.',
    'Flexionar verbos direcionais entre emissor, receptor e referentes no espaço.',
    'Relatos de ações envolvendo múltiplas pessoas.',
    2, 80, 'publicado'
),
(
    '20000000-0000-4000-8000-000000000203',
    '10000000-0000-4000-8000-000000000002',
    'Unidade 3: Espaço Topográfico e Classificadores (CL)',
    'Uso do espaço neutro para referenciação pronominal e emprego de classificadores de forma, tamanho e deslocamento.',
    'Posicionar referentes no espaço e manter consistência de apontamento; descrever cenas usando classificadores.',
    'Narrativas visuais, descrição de ambientes e trajetos.',
    3, 80, 'publicado'
),
-- Curso 3: Libras Avançado
(
    '20000000-0000-4000-8000-000000000301',
    '10000000-0000-4000-8000-000000000003',
    'Unidade 1: Semântica, Iconicidade e Variação Regional',
    'Relações entre forma e significado, polissemia, metáforas visuais e diversidade lexical da Libras pelo Brasil.',
    'Diferenciar sinais icônicos de arbitrários; respeitar variações regionais sem estigmatização.',
    'Interação com sinalizantes de diferentes estados e análise semântica.',
    1, 80, 'publicado'
),
(
    '20000000-0000-4000-8000-000000000302',
    '10000000-0000-4000-8000-000000000003',
    'Unidade 2: Coesão Textual, Role-Shift e Tradução',
    'Mudança de perspectiva corporal (role-shift) e princípios de equivalência cultural na tradução Libras–Português.',
    'Alternar personagens em discursos diretos usando rotação de tronco/olhar; evitar tradução literal palavra por sinal.',
    'Contação de histórias, palestras e mediação linguística avançada.',
    2, 85, 'publicado'
),
-- Curso 4: Libras Aplicada
(
    '20000000-0000-4000-8000-000000000401',
    '10000000-0000-4000-8000-000000000004',
    'Unidade 1: Atendimento Acessível ao Público e Saúde',
    'Protocolos visuais de recepção, orientação espacial em prédios públicos e comunicação inicial em situações de saúde.',
    'Acolher pessoas surdas com autonomia; orientar locais e identificar necessidades básicas de atendimento.',
    'Secretarias, bibliotecas, hospitais, balcões de atendimento.',
    1, 80, 'publicado'
),
(
    '20000000-0000-4000-8000-000000000402',
    '10000000-0000-4000-8000-000000000004',
    'Unidade 2: Libras no Contexto Educacional e Universitário',
    'Vocabulário acadêmico essencial, estratégias visuais para docentes e colaboração ética com intérpretes (TILS).',
    'Empregar sinais do cotidiano escolar/universitário e adaptar a dinâmica de aula para acessibilidade visual.',
    'Escolas, universidades, monitorias e projetos de extensão.',
    2, 80, 'publicado'
)
ON CONFLICT (id) DO NOTHING;

-- ============================================================================
-- 3. LIÇÕES (33 lições ricas em conteúdo pedagógico)
-- ============================================================================
INSERT INTO lessons (
    id, unit_id, title, description, introduction, explanation,
    lesson_type, display_order, estimated_minutes, min_mastery_percent, content_status
) VALUES
-- Básico U1
(
    '30000000-0000-4000-8000-000000001101',
    '20000000-0000-4000-8000-000000000101',
    'Libras como Língua Natural',
    'Por que a Libras é uma língua completa e não mímica nem português manual.',
    'Antes de aprender os primeiros sinais, é essencial entender o estatuto linguístico da Libras.',
    'A Libras (Língua Brasileira de Sinais) é uma língua natural de modalidade viso-espacial, com fonologia, morfologia, sintaxe e semântica próprias (Quadros; Karnopp, 2004). Ela NÃO é universal (cada país tem sua língua de sinais, como ASL nos EUA ou LGP em Portugal) e NÃO é uma versão gestual do português. Usar sinais na ordem exata do português chama-se "português sinalizado" e prejudica a clareza para muitos surdos.',
    'standard', 1, 6, 75, 'publicado'
),
(
    '30000000-0000-4000-8000-000000001102',
    '20000000-0000-4000-8000-000000000101',
    'Cultura Surda e Boas Práticas de Comunicação',
    'Contato visual, chamamento respeitoso e o papel do intérprete (TILS).',
    'Aprender uma língua envolve compreender as normas sociais da comunidade que a utiliza.',
    'Na Cultura Surda, o contato visual é indispensável: desviar o olhar durante uma conversa equivale a "tapar os ouvidos". Para chamar a atenção de uma pessoa surda, dê um leve toque no ombro ou braço, ou acene discretamente no campo visual — nunca grite ou balance objetos bruscamente. Ao conversar via Tradutor e Intérprete de Libras (TILS), olhe e dirija-se diretamente à pessoa surda, não ao intérprete.',
    'standard', 2, 6, 75, 'publicado'
),
(
    '30000000-0000-4000-8000-000000001103',
    '20000000-0000-4000-8000-000000000101',
    'Direitos Linguísticos: Lei 10.436/2002 e Decreto 5.626/2005',
    'Marcos legais que reconhecem a Libras no Brasil.',
    'Conheça os dois documentos legais fundamentais que garantem a Libras na educação e nos serviços públicos.',
    'A Lei Federal nº 10.436/2002 reconhece a Libras como meio legal de comunicação e expressão das comunidades surdas do Brasil, determinando que o poder público apoie seu uso e difusão (sem substituir a modalidade escrita do português). Já o Decreto nº 5.626/2005 regulamentou essa lei, tornando obrigatória a disciplina de Libras nos cursos de licenciatura e fonoaudiologia e garantindo o direito à educação bilíngue e ao atendimento acessível.',
    'checkpoint', 3, 5, 75, 'publicado'
),
-- Básico U2
(
    '30000000-0000-4000-8000-000000001201',
    '20000000-0000-4000-8000-000000000102',
    'Configuração de Mão (CM) e Ponto de Articulação (PA)',
    'Os dois primeiros parâmetros formadores dos sinais e os pares mínimos.',
    'Assim como o português combina sons, a Libras combina 5 parâmetros visuais.',
    '1) Configuração de Mão (CM) é o formato que a mão assume (ex.: mão aberta, dedo indicador estendido, mão em "S"). 2) Ponto de Articulação (PA) é o lugar do corpo ou do espaço neutro onde o sinal é feito (testa, queixo, peito, espaço neutro). Quando dois sinais diferem em apenas um parâmetro, formam um "par mínimo": por exemplo, APRENDER (na testa) e SÁBADO (na boca) compartilham CM e movimento de abrir/fechar, mudando apenas o Ponto de Articulação!',
    'standard', 1, 7, 80, 'publicado'
),
(
    '30000000-0000-4000-8000-000000001202',
    '20000000-0000-4000-8000-000000000102',
    'Movimento (M), Orientação (Or) e Expressões Não Manuais (ENM)',
    'Dinâmica espacial, direção da palma e o papel gramatical do rosto.',
    'Um sinal não é apenas a posição da mão: trajetória, palma e rosto definem o sentido.',
    '3) Movimento (M): trajetória da mão no espaço (retilíneo, circular, ondulatório, repetido ou estático). 4) Orientação da Palma (Or): direção para onde a palma aponta (para frente, para o corpo, para cima, para baixo). 5) Expressões Não Manuais (ENM): movimentos do rosto, olhos, cabeça e tronco. As ENM não são mero "teatro": elas têm função GRAMATICAL, diferenciando perguntas, negações e intensidades.',
    'standard', 2, 7, 80, 'publicado'
),
(
    '30000000-0000-4000-8000-000000001203',
    '20000000-0000-4000-8000-000000000102',
    'Datilologia: O Alfabeto Manual na Prática',
    'Quando usar soletração manual e como evitar o vício de soletrar tudo.',
    'O alfabeto manual representa as letras do português com as mãos, mas não é a Libras inteira.',
    'A datilologia é usada principalmente para nomes próprios de pessoas, lugares sem sinal específico, siglas e empréstimos linguísticos. Mantenha a mão na altura do ombro dominante, com a palma geralmente voltada para o interlocutor, em ritmo fluido (sem "empurrar" cada letra). Ao aprender um termo comum, use o sinal próprio da Libras, não a soletração letra por letra.',
    'checkpoint', 3, 6, 80, 'publicado'
),
-- Básico U3
(
    '30000000-0000-4000-8000-000000001301',
    '20000000-0000-4000-8000-000000000103',
    'Cumprimentos e Expressões de Cortesia',
    'Sinais de OI, TUDO-BEM, BOM-DIA, OBRIGADO, POR-FAVOR e DESCULPA.',
    'Aprenda os sinais essenciais para iniciar e encerrar interações com cordialidade.',
    'Em Libras, cumprimentos combinam movimento manual claro e expressão facial acolhedora. OI usa a mão em "I" ou aceno leve; TUDO-BEM une o sinal de TUDO/BOM com expressão interrogativa (sobrancelhas levemente erguidas) ao perguntar e afirmativa ao responder; BOM-DIA combina BOM (na boca abrindo para frente) + DIA; OBRIGADO parte da testa para frente com a palma voltada para si.',
    'standard', 1, 7, 80, 'publicado'
),
(
    '30000000-0000-4000-8000-000000001302',
    '20000000-0000-4000-8000-000000000103',
    'Apresentação Pessoal e Identidade',
    'Como dizer seu nome, sinal pessoal, e informar se é ouvinte ou surdo.',
    'Na comunidade surda, apresentar-se inclui o nome (em datilologia) e o "sinal pessoal" quando houver.',
    'Estrutura típica: OI! MEU NOME [datilologia]. EU OUVINTE (ou EU SURDO). EU APRENDER LIBRAS. O sinal de NOME usa os dedos indicador e médio unidos tocando horizontalmente no espaço neutro; OUVINTE é articulado próximo à orelha fechando a mão em direção à boca/ouvido; SURDO toca próximo à orelha e depois à boca. Lembre-se: o "sinal de batismo" pessoal é dado por pessoas surdas da comunidade, nunca inventado por conta própria.',
    'standard', 2, 7, 80, 'publicado'
),
(
    '30000000-0000-4000-8000-000000001303',
    '20000000-0000-4000-8000-000000000103',
    'Números Cardinais, Idade e Noções de Tempo',
    'Diferenciação entre números cardinais, quantidades e marcação temporal.',
    'Em Libras, os números de 1 a 4 têm configuração específica que muda quando expressam quantidade ou idade.',
    'Nos números cardinais isolados (ex.: número de telefone), 1 a 4 usam a palma voltada para dentro (em algumas regiões, para fora); já em quantidades ("tenho 2 livros"), a palma volta-se para frente. Para tempo: ONTEM usa configuração em "L" ou polegar voltado para trás por cima do ombro; HOJE/AGORA é articulado no espaço neutro à frente do corpo com movimento descendente duplo; AMANHÃ parte da têmpora/testa para frente.',
    'checkpoint', 3, 8, 80, 'publicado'
),
-- Básico U4
(
    '30000000-0000-4000-8000-000000001401',
    '20000000-0000-4000-8000-000000000104',
    'Família e Relações de Parentesco',
    'Sinais compostos de gênero e parentesco: MÃE, PAI, IRMÃO, FILHO e AMIGO.',
    'Muitos sinais de parentesco em Libras combinam o sinal base com o marcador de gênero.',
    'Na Libras tradicional (INES/MEC), o marcador masculino (HOMEM) é articulado na região do queixo ("barba") e o feminino (MULHER) deslizando o polegar na bochecha. Assim, MÃE = MULHER + BEIJAR-MÃO (ou sinal específico regional), PAI = HOMEM + BEIJAR-MÃO, FILHO = BEBÊ/NASCER + marcador de gênero. AMIGO é feito no peito com a mão em "A" ou palma sobre o coração.',
    'standard', 1, 7, 80, 'publicado'
),
(
    '30000000-0000-4000-8000-000000001402',
    '20000000-0000-4000-8000-000000000104',
    'Cores e Adjetivos Visuais',
    'Vocabulário de cores básicas e como a ENM intensifica adjetivos.',
    'Em Libras, adjetivos não têm flexão de gênero ou número como no português, mas ganham intensidade pela expressão facial e ritmo.',
    'Exemplos de cores: AZUL (soletração rítmica A-Z-U-L ou sinal regional), AMARELO (dedo indicador deslizando na ponte do nariz para baixo), VERDE (mão em "V" deslizando sobre o dorso da outra mão, com variações regionais). Para dizer "muito grande" ou "muito pequeno", o tamanho do movimento e a expressão facial (bochechas infladas para grande; olhos semicerrados para pequeno) substituem o advérbio "muito".',
    'standard', 2, 7, 80, 'publicado'
),
(
    '30000000-0000-4000-8000-000000001403',
    '20000000-0000-4000-8000-000000000104',
    'Revisão Integrada do Nível Básico',
    'Checkpoint final reunindo cultura surda, 5 parâmetros, cumprimentos, tempo e família.',
    'Consolide tudo o que aprendeu no nível Básico antes de avançar para a sintaxe intermediária.',
    'Nesta revisão, você aplicará os cinco parâmetros fonológicos, regras de cortesia comunicativa, marcação temporal (ONTEM/HOJE/AMANHÃ) e noções de família e adjetivos em situações reais.',
    'review', 3, 8, 80, 'publicado'
),
-- Intermediário U1
(
    '30000000-0000-4000-8000-000000002101',
    '20000000-0000-4000-8000-000000000201',
    'Ordem Frasal: SVO e Tópico–Comentário',
    'Como a Libras organiza a informação destacando o tema principal.',
    'Diferente do português rígido em Sujeito–Verbo–Objeto, a Libras privilegia a organização visual e informacional.',
    'A ordem básica pode ser SVO ("EU GOSTAR LIBRAS"), mas é muito frequente a topicalização (OSV / Tópico–Comentário): coloca-se primeiro o tema em foco com leve elevação de sobrancelhas, seguido do comentário. Exemplo: "LIVRO (tópico), EU JÁ LER" = "O livro, eu já li". Não existem artigos ("o", "a", "um") nem verbo "ser/estar" de ligação na maioria das frases.',
    'standard', 1, 8, 80, 'publicado'
),
(
    '30000000-0000-4000-8000-000000002102',
    '20000000-0000-4000-8000-000000000201',
    'Interrogativas e Negativas via Expressões Não Manuais',
    'O rosto como operador gramatical obrigatório em perguntas e negações.',
    'Em Libras, duas frases com os mesmos sinais manuais podem ser afirmação ou pergunta apenas pela ENM.',
    'Perguntas Sim/Não (ex.: "Você gosta de Libras?") exigem sobrancelhas LEVANTADAS e leve inclinação da cabeça para frente. Perguntas Q-U (quem, onde, quando, por quê, qual) exigem sobrancelhas FRANZIDAS. Já a negação pode ser feita com o sinal NÃO, com negação incorporada ao verbo (TER-NÃO, SABER-NÃO) ou com movimento negativo de cabeça simultâneo à frase.',
    'standard', 2, 8, 80, 'publicado'
),
(
    '30000000-0000-4000-8000-000000002103',
    '20000000-0000-4000-8000-000000000201',
    'Advérbios de Tempo no Início da Frase',
    'Como a Libras marca passado, presente e futuro sem conjugação verbal.',
    'Os verbos em Libras não mudam de terminação como "fui / vou / irei". O tempo é marcado no discurso!',
    'Para situar uma ação no passado ou futuro, sinaliza-se o marcador temporal (ONTEM, PASSADO, SEMANA-PASSADA, AMANHÃ, FUTURO) preferencialmente no início da frase, estabelecendo a linha do tempo para tudo o que vem depois. Exemplo: "ONTEM EU IR UNIVERSIDADE" significa "Ontem eu fui à universidade".',
    'checkpoint', 3, 7, 80, 'publicado'
),
-- Intermediário U2
(
    '30000000-0000-4000-8000-000000002201',
    '20000000-0000-4000-8000-000000000202',
    'Verbos Simples (Sem Concordância)',
    'Verbos ancorados no corpo que exigem pronomes explícitos para sujeito e objeto.',
    'Nem todo verbo em Libras pode ser direcionado no espaço.',
    'Verbos simples (ou planos) são articulados em contato com o corpo ou com trajetória fixa, como GOSTAR, SABER, CONHECER, APRENDER e TRABALHAR. Como não mudam de direção para indicar quem pratica ou recebe a ação, exigem pronomes ou substantivos explícitos na frase (ex.: "EU GOSTAR VOCÊ").',
    'standard', 1, 7, 80, 'publicado'
),
(
    '30000000-0000-4000-8000-000000002202',
    '20000000-0000-4000-8000-000000000202',
    'Verbos com Concordância (Direcionais)',
    'Como a trajetória do verbo indica sujeito e objeto sem precisar repetir pronomes.',
    'Nos verbos direcionais, o próprio movimento da mão mostra "quem faz para quem".',
    'Verbos com concordância (como AJUDAR, DAR, PERGUNTAR, AVISAR, RESPONDER) deslocam-se do ponto do sujeito até o ponto do objeto no espaço. Se você sinaliza AJUDAR partindo de VOCÊ até o seu próprio peito, significa "Você me ajuda"; se parte do seu peito para o interlocutor, significa "Eu te ajudo".',
    'standard', 2, 8, 80, 'publicado'
),
(
    '30000000-0000-4000-8000-000000002203',
    '20000000-0000-4000-8000-000000000202',
    'Verbos Espaciais e Locativos',
    'Verbos que incorporam origem, trajeto e destino físico no espaço.',
    'Verbos espaciais representam deslocamentos reais ou metafóricos entre lugares.',
    'Verbos como IR, VIR, MUDAR-SE e COLOCAR flexionam de acordo com locais estabelecidos no espaço topográfico (ex.: ponto A = casa, ponto B = escola). A velocidade e o contorno do movimento também informam o modo da ação (ir rápido, ir devagar, ir em zigue-zague).',
    'checkpoint', 3, 7, 80, 'publicado'
),
-- Intermediário U3
(
    '30000000-0000-4000-8000-000000002301',
    '20000000-0000-4000-8000-000000000203',
    'Referentes no Espaço Neutro',
    'Como ancorar pessoas e objetos ausentes à esquerda e à direita para manter a coesão.',
    'Quando falamos de alguém que não está presente, criamos um "ponto de referência" no espaço.',
    'Ao mencionar "meu irmão" e apontar para o lado esquerdo do espaço neutro, aquele ponto passa a representar seu irmão durante todo o discurso. Ao mencionar "minha amiga" e apontar para a direita, você pode comparar os dois ou direcionar verbos entre esquerda e direita sem repetir os nomes.',
    'standard', 1, 7, 80, 'publicado'
),
(
    '30000000-0000-4000-8000-000000002302',
    '20000000-0000-4000-8000-000000000203',
    'Classificadores (CL): Formas, Pessoas e Veículos',
    'Morfemas visuais que descrevem aparência, posição e movimento de entidades.',
    'Os classificadores são um dos recursos mais expressivos e econômicos das línguas de sinais.',
    'Um Classificador (CL) usa uma configuração de mão específica para representar uma classe de objetos ou seres: por exemplo, dedo indicador em pé (CL para pessoa andando/em pé), mão horizontal fechada (CL para carro ou veículo), mãos em "C" ou "L" delineando objetos cilíndricos ou retangulares (mesa, copo, quadro).',
    'standard', 2, 8, 80, 'publicado'
),
(
    '30000000-0000-4000-8000-000000002303',
    '20000000-0000-4000-8000-000000000203',
    'Checkpoint Intermediário: Narrativa Visual',
    'Integração de Tópico–Comentário, verbos direcionais e classificadores.',
    'Pratique a análise estrutural de pequenas narrativas em Libras.',
    'Revise como tempo inicial, referentes espaciais, concordância verbal e classificadores trabalham juntos para gerar enunciados naturais em Libras.',
    'review', 3, 8, 80, 'publicado'
),
-- Avançado U1
(
    '30000000-0000-4000-8000-000000003101',
    '20000000-0000-4000-8000-000000000301',
    'Iconicidade, Arbitrariedade e Metáforas Visuais',
    'Por que sinais icônicos continuam sendo linguísticos e convencionais.',
    'Nem todo sinal "parece" com o que representa — e mesmo os icônicos seguem regras gramaticais.',
    'Sinais icônicos (como ÁRVORE ou CASA) guardam relação visual com o referente, mas variam de língua para língua (a "árvore" em Libras difere da ASL). Já sinais arbitrários (como SÁBADO, POR-FAVOR, OBRIGADO) não têm semelhança visual direta. Metáforas conceituais também existem, como associar "para cima" a positivo/crescimento e "coração/peito" a sentimentos.',
    'standard', 1, 8, 80, 'publicado'
),
(
    '30000000-0000-4000-8000-000000003102',
    '20000000-0000-4000-8000-000000000301',
    'Variação Linguística e Regionalismos no Brasil',
    'A riqueza lexical da Libras entre estados e gerações.',
    'Assim como o português tem "aipim / macaxeira / mandioca", a Libras tem variações regionais legítimas.',
    'Sinais como VERDE, LARANJA, BANHEIRO, PAI e RÁPIDO possuem variantes reconhecidas entre Bahia, São Paulo, Rio de Janeiro, Minas Gerais e Rio Grande do Sul. Não existe uma única variante "mais certa": conhecer o contexto regional do interlocutor evita ruídos de comunicação.',
    'standard', 2, 7, 80, 'publicado'
),
(
    '30000000-0000-4000-8000-000000003103',
    '20000000-0000-4000-8000-000000000301',
    'Registro Formal, Informal e Expressões Idiomáticas',
    'Adaptação do discurso em palestras, aulas e conversas cotidianas.',
    'A sinalização muda de tamanho, velocidade e escolha lexical conforme o contexto social.',
    'Em contextos formais (palestras, bancas acadêmicas), o espaço de sinalização tende a ser mais amplo e articulado com clareza, evitando gírias locais. Já expressões idiomáticas surdas condensam sentidos complexos em poucos sinais e ENM marcantes (ex.: sinal de "CAIR-A-FICHA" / "COMPREENDER-DE-REPENTE" na testa).',
    'checkpoint', 3, 7, 80, 'publicado'
),
-- Avançado U2
(
    '30000000-0000-4000-8000-000000003201',
    '20000000-0000-4000-8000-000000000302',
    'Role-Shift: Mudança de Perspectiva e Discurso Direto',
    'Como assumir a voz e postura de diferentes personagens em um relato.',
    'Em vez de repetir "ele disse que...", a Libras usa o corpo e o olhar para encenar o diálogo.',
    'No role-shift (mudança de papel/perspectiva), o sinalizante gira sutilmente os ombros e muda a direção do olhar e a expressão facial para alternar entre o narrador e cada personagem, mantendo a coerência espacial previamente estabelecida.',
    'standard', 1, 8, 85, 'publicado'
),
(
    '30000000-0000-4000-8000-000000003202',
    '20000000-0000-4000-8000-000000000302',
    'Princípios de Tradução e Equivalência Cultural',
    'Por que traduzir sentido vale mais que traduzir palavras isoladas.',
    'Traduzir entre modalidades diferentes (oral-auditiva e viso-espacial) exige reestruturação gramatical.',
    'Uma tradução fiel busca equivalência semântica e pragmática: reorganiza o texto na ordem Tópico–Comentário, substitui preposições e artigos por relações espaciais e explicita referências visuais quando necessário, respeitando o público surdo.',
    'standard', 2, 8, 85, 'publicado'
),
(
    '30000000-0000-4000-8000-000000003203',
    '20000000-0000-4000-8000-000000000302',
    'Checkpoint Avançado: Análise Discursiva',
    'Síntese de variação linguística, role-shift e equivalência tradutória.',
    'Avalie decisões discursivas e de tradução em contextos formais e narrativos.',
    'Este checkpoint consolida competências avançadas de leitura crítica, coesão por role-shift e escolhas tradutórias adequadas.',
    'review', 3, 8, 85, 'publicado'
),
-- Aplicada U1
(
    '30000000-0000-4000-8000-000000004101',
    '20000000-0000-4000-8000-000000000401',
    'Acolhimento Inicial no Atendimento ao Público',
    'Sinais de POSSO-AJUDAR, ESPERAR, DOCUMENTO e CALMA.',
    'Os primeiros 30 segundos de um atendimento definem se a pessoa surda se sente acolhida ou excluída.',
    'Ao receber um cidadão ou estudante surdo: faça contato visual, sinalize OI! EU POSSO AJUDAR? Se não compreender algo de imediato, sinalize DESCULPA, DEVAGAR POR-FAVOR ou use papel/tela como apoio complementar sem demonstrar impaciência.',
    'standard', 1, 6, 80, 'publicado'
),
(
    '30000000-0000-4000-8000-000000004102',
    '20000000-0000-4000-8000-000000000401',
    'Orientações Espaciais e Setores',
    'Como indicar SALA, BIBLIOTECA, BANHEIRO, DIREITA, ESQUERDA e HORÁRIO.',
    'Indicar caminhos em Libras usa o espaço à frente do corpo como um mapa visual.',
    'Combine o sinal do local (ex.: BIBLIOTECA = LIVRO + SALA/LOCAL; BANHEIRO) com direcionamento claro do braço/mão para direita, esquerda, andar de cima ou de baixo, acompanhando com o olhar para o trajeto indicado.',
    'standard', 2, 6, 80, 'publicado'
),
(
    '30000000-0000-4000-8000-000000004103',
    '20000000-0000-4000-8000-000000000401',
    'Situações de Saúde Básica e Urgência',
    'Sinais de DOR, MÉDICO, PRECISAR, AJUDA e apontamento corporal.',
    'Em atendimentos de saúde, localizar a dor e expressar intensidade é vital.',
    'O sinal de DOR (mão em "F" ou dedos flexionados vibrando próximo ao local ou no espaço neutro) pode ser articulado diretamente próximo à região afetada (cabeça, estômago, braço), enquanto a expressão facial indica a intensidade da dor.',
    'checkpoint', 3, 7, 80, 'publicado'
),
-- Aplicada U2
(
    '30000000-0000-4000-8000-000000004201',
    '20000000-0000-4000-8000-000000000402',
    'Vocabulário Acadêmico e Escolar',
    'Sinais de UNIVERSIDADE, PROFESSOR, ALUNO, PROVA e TRABALHO.',
    'Comunicação direta no ambiente de ensino médio e superior.',
    'UNIVERSIDADE combina o sinal de U/ESTUDAR ou movimento circular característico; PROFESSOR usa a configuração em "P" à frente do peito; ALUNO combina ESTUDAR + PESSOA; PROVA e TRABALHO permitem combinar datas, prazos e orientações de avaliação.',
    'standard', 1, 7, 80, 'publicado'
),
(
    '30000000-0000-4000-8000-000000004202',
    '20000000-0000-4000-8000-000000000402',
    'Estratégias Visuais em Sala de Aula e Parceria com TILS',
    'Boas práticas didáticas para professores com alunos surdos.',
    'Acessibilidade em sala vai além da presença do intérprete.',
    '1) Nunca fale de costas enquanto escreve no quadro; 2) Disponibilize slides e roteiros com antecedência ao TILS; 3) Evite ler slides rapidamente sem pausa visual; 4) Priorize recursos visuais (diagramas, mapas mentais, vídeos legendados) e dê tempo para o aluno alternar o olhar entre o intérprete e a lousa.',
    'standard', 2, 7, 80, 'publicado'
),
(
    '30000000-0000-4000-8000-000000004203',
    '20000000-0000-4000-8000-000000000402',
    'Checkpoint: Atendimento e Sala de Aula Inclusiva',
    'Simulação de decisões de acolhimento e acessibilidade acadêmica.',
    'Aplique os sinais e protocolos aprendidos em cenários reais de atendimento e ensino.',
    'Este checkpoint valida sua capacidade de acolher, orientar espaços e colaborar adequadamente com estudantes surdos e intérpretes.',
    'review', 3, 7, 80, 'publicado'
)
ON CONFLICT (id) DO NOTHING;

-- ============================================================================
-- 4. DICIONÁRIO VISUAL DE LIBRAS (32 sinais publicados com 5 parâmetros)
-- ============================================================================
INSERT INTO dictionary_entries (
    id, course_id, canonical_key, term_pt, category, usage_context,
    regional_variations, source_reference, content_status, validated_by, validated_at
) VALUES
('40000000-0000-4000-8000-000000000001', '10000000-0000-4000-8000-000000000001', 'oi', 'Oi / Olá', 'Saudações', 'Cumprimento informal ao iniciar uma conversa ou chamar atenção visualmente.', 'Variação entre aceno aberto e mão em configuração "I".', 'INES / Libras em Contexto (MEC)', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
('40000000-0000-4000-8000-000000000002', '10000000-0000-4000-8000-000000000001', 'tudo-bem', 'Tudo bem?', 'Saudações', 'Pergunta ou resposta sobre estado geral; a ENM define se é pergunta ou afirmação.', 'Pode ser sinalizado com uma ou duas mãos em joinha após BOM.', 'INES / Libras em Contexto (MEC)', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
('40000000-0000-4000-8000-000000000003', '10000000-0000-4000-8000-000000000001', 'bom-dia', 'Bom dia', 'Saudações', 'Cumprimento matinal composto por BOM + DIA.', 'A letra "D" em DIA pode variar em fluidez conforme a região.', 'INES / FENEIS', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
('40000000-0000-4000-8000-000000000004', '10000000-0000-4000-8000-000000000001', 'obrigado', 'Obrigado(a)', 'Cortesia', 'Expressão de gratidão após receber ajuda, objeto ou atenção.', 'Pode ser feito com uma mão (informal) ou duas mãos (enfático).', 'INES / Libras em Contexto (MEC)', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
('40000000-0000-4000-8000-000000000005', '10000000-0000-4000-8000-000000000001', 'por-favor', 'Por favor', 'Cortesia', 'Usado ao fazer pedidos educados ou solicitar repetição.', 'Diferencia-se de COM-LICENÇA pela ENM e trajetória suave.', 'UFRJ / INES', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
('40000000-0000-4000-8000-000000000006', '10000000-0000-4000-8000-000000000001', 'desculpa', 'Desculpa', 'Cortesia', 'Pedido de desculpas por erro, atraso ou interrupção.', 'Executado no queixo com expressão de arrependimento.', 'INES / Libras em Contexto (MEC)', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
('40000000-0000-4000-8000-000000000007', '10000000-0000-4000-8000-000000000001', 'nome', 'Nome', 'Apresentação', 'Usado para perguntar ou informar o nome antes da datilologia.', 'Algumas regiões realizam em arco curto ou toque único.', 'INES / Libras em Contexto (MEC)', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
('40000000-0000-4000-8000-000000000008', '10000000-0000-4000-8000-000000000001', 'surdo', 'Surdo(a)', 'Identidade', 'Identificação identitária e linguística da pessoa surda.', 'Articulação padrão orelha-boca; não confundir com termo pejorativo.', 'INES / FENEIS', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
('40000000-0000-4000-8000-000000000009', '10000000-0000-4000-8000-000000000001', 'ouvinte', 'Ouvinte', 'Identidade', 'Pessoa que ouve (não surda), falante de língua oral.', 'Feito próximo à orelha com fechamento suave dos dedos.', 'INES / UFRJ', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
('40000000-0000-4000-8000-000000000010', '10000000-0000-4000-8000-000000000001', 'aprender', 'Aprender', 'Educação', 'Indicar aquisição de conhecimento; par mínimo de SÁBADO.', 'Forma clássica na testa com fechamento em "S" repetido.', 'Quadros & Karnopp (2004)', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
('40000000-0000-4000-8000-000000000011', '10000000-0000-4000-8000-000000000001', 'sabado', 'Sábado', 'Tempo', 'Dia da semana; forma par mínimo com APRENDER pelo Ponto de Articulação.', 'Articulado próximo à boca.', 'Quadros & Karnopp (2004)', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
('40000000-0000-4000-8000-000000000012', '10000000-0000-4000-8000-000000000001', 'hoje', 'Hoje / Agora', 'Tempo', 'Situar ações no presente imediato; usado no início da frase.', 'Movimento duplo curto para baixo à frente do corpo.', 'INES / Libras em Contexto (MEC)', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
('40000000-0000-4000-8000-000000000013', '10000000-0000-4000-8000-000000000001', 'ontem', 'Ontem', 'Tempo', 'Situar ações no passado próximo.', 'Variantes regionais com polegar ou configuração em "L".', 'INES / Libras em Contexto (MEC)', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
('40000000-0000-4000-8000-000000000014', '10000000-0000-4000-8000-000000000001', 'amanha', 'Amanhã', 'Tempo', 'Situar ações no futuro próximo.', 'Parte da lateral da testa/têmpora projetando-se para frente.', 'INES / Libras em Contexto (MEC)', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
('40000000-0000-4000-8000-000000000015', '10000000-0000-4000-8000-000000000001', 'mae', 'Mãe', 'Família', 'Sinal composto por MULHER + BEIJAR-MÃO (ou sinal unitário moderno).', 'Alguns estados utilizam sinal simples no dorso da mão.', 'INES / FENEIS', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
('40000000-0000-4000-8000-000000000016', '10000000-0000-4000-8000-000000000001', 'pai', 'Pai', 'Família', 'Sinal composto por HOMEM + BEIJAR-MÃO.', 'Variação entre "barba" no queixo seguida de beijo na mão.', 'INES / FENEIS', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
('40000000-0000-4000-8000-000000000017', '10000000-0000-4000-8000-000000000001', 'amigo', 'Amigo(a)', 'Família', 'Referir-se a amizade, colega próximo ou companheiro.', 'Variação com mão em "A" ou palma aberta tocando o peito.', 'INES / Libras em Contexto (MEC)', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
('40000000-0000-4000-8000-000000000018', '10000000-0000-4000-8000-000000000001', 'azul', 'Azul', 'Cores', 'Cor azul em descrições visuais e vestuário.', 'Soletração rítmica A-Z-U-L ou sinal específico em algumas regiões.', 'INES / Libras em Contexto (MEC)', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
('40000000-0000-4000-8000-000000000019', '10000000-0000-4000-8000-000000000001', 'verde', 'Verde', 'Cores', 'Cor verde em objetos, natureza e sinalização.', 'Forte variação regional: "V" no dorso da mão (SP/RJ) ou no queixo.', 'INES / FENEIS', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
('40000000-0000-4000-8000-000000000020', '10000000-0000-4000-8000-000000000001', 'amarelo', 'Amarelo', 'Cores', 'Cor amarela em descrições visuais.', 'Indicador deslizando pela ponte do nariz.', 'INES / Libras em Contexto (MEC)', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
-- Intermediário
('40000000-0000-4000-8000-000000000021', '10000000-0000-4000-8000-000000000002', 'gostar', 'Gostar', 'Verbos Simples', 'Verbo sem concordância espacial; exige sujeito/objeto explícitos.', 'Movimento circular suave da palma no centro do peito.', 'Quadros & Karnopp (2004)', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
('40000000-0000-4000-8000-000000000022', '10000000-0000-4000-8000-000000000002', 'ajudar', 'Ajudar', 'Verbos com Concordância', 'Verbo direcional: desloca-se do sujeito até o beneficiário da ação.', 'Direção muda conforme quem ajuda quem.', 'Quadros & Karnopp (2004)', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
('40000000-0000-4000-8000-000000000023', '10000000-0000-4000-8000-000000000002', 'perguntar', 'Perguntar', 'Verbos com Concordância', 'Verbo direcional acompanhado de ENM interrogativa quando em pergunta.', 'Pode usar indicador em gancho indo em direção ao interlocutor.', 'INES / Libras em Contexto (MEC)', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
('40000000-0000-4000-8000-000000000024', '10000000-0000-4000-8000-000000000002', 'querer', 'Querer', 'Verbos', 'Expressar desejo ou intenção; possui forma negativa incorporada (QUERER-NÃO).', 'Puxar dedos curvados em direção ao próprio corpo.', 'UFRJ / INES', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
('40000000-0000-4000-8000-000000000025', '10000000-0000-4000-8000-000000000002', 'ir', 'Ir', 'Verbos Espaciais', 'Deslocamento a partir da origem até um destino no espaço.', 'A trajetória segue o local estabelecido no espaço topográfico.', 'Quadros & Karnopp (2004)', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
-- Avançado
('40000000-0000-4000-8000-000000000026', '10000000-0000-4000-8000-000000000003', 'traduzir', 'Traduzir / Interpretar', 'Comunicação', 'Mediação entre línguas (Português–Libras).', 'Alternância rítmica das mãos em frente ao peito.', 'INES / UFES', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
('40000000-0000-4000-8000-000000000027', '10000000-0000-4000-8000-000000000003', 'compreender', 'Compreender / Entender', 'Cognição', 'Confirmar entendimento ou expressar dúvida (com ENM negativa/interrogativa).', 'Indicador e médio ou mão fechada abrindo na testa.', 'INES / Libras em Contexto (MEC)', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
-- Aplicada
('40000000-0000-4000-8000-000000000028', '10000000-0000-4000-8000-000000000004', 'universidade', 'Universidade', 'Acadêmico', 'Referir-se à instituição de ensino superior.', 'Variação entre "U" circular e sinal próprio da instituição (ex.: UESB).', 'INES / FENEIS', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
('40000000-0000-4000-8000-000000000029', '10000000-0000-4000-8000-000000000004', 'professor', 'Professor(a)', 'Acadêmico', 'Docente em ambiente escolar ou universitário.', 'Configuração em "P" alternando ou avançando à frente do peito.', 'INES / Libras em Contexto (MEC)', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
('40000000-0000-4000-8000-000000000030', '10000000-0000-4000-8000-000000000004', 'escola', 'Escola', 'Acadêmico', 'Estabelecimento de ensino; composto por CASA + ESTUDAR.', 'Sinalizado no espaço neutro à frente do corpo.', 'UFRJ / INES', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
('40000000-0000-4000-8000-000000000031', '10000000-0000-4000-8000-000000000004', 'banheiro', 'Banheiro', 'Atendimento', 'Orientação espacial indispensável em recepções e prédios públicos.', 'Forte variação regional (mão em "B" batendo no braço ou "W/B" no espaço).', 'INES / FENEIS', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW()),
('40000000-0000-4000-8000-000000000032', '10000000-0000-4000-8000-000000000004', 'dor', 'Dor', 'Saúde', 'Indicar dor física; o Ponto de Articulação localiza o órgão/região afetada.', 'Vibração dos dedos próxima ao local da dor com ENM de desconforto.', 'INES / Saúde Acessível', 'publicado', 'Curadoria Pedagógica Sinaliza', NOW())
ON CONFLICT (id) DO NOTHING;

-- Metadados dos 5 parâmetros fonológicos para os 32 sinais
INSERT INTO libras_sign_metadata (
    dictionary_entry_id, gloss, hand_configuration, point_of_articulation,
    movement_type, palm_orientation, non_manual_expressions, requires_full_torso_frame
) VALUES
('40000000-0000-4000-8000-000000000001', 'OI', 'Mão em "I" (ou palma aberta)', 'Espaço neutro (altura do ombro)', 'Aceno lateral curto', 'Para frente (interlocutor)', 'Sorriso acolhedor e contato visual', true),
('40000000-0000-4000-8000-000000000002', 'TUDO-BEM', 'Mão fechada abrindo + polegar em joinha', 'Boca -> Espaço neutro', 'Retilíneo para frente com elevação curta', 'Para cima / lateral', 'Sobrancelhas erguidas na pergunta; aceno leve na resposta', true),
('40000000-0000-4000-8000-000000000003', 'BOM-DIA', 'Mão em concha -> configuração "D"', 'Boca -> Espaço neutro', 'Abertura para frente + movimento curto de "D"', 'Para frente', 'Expressão facial cordial', true),
('40000000-0000-4000-8000-000000000004', 'OBRIGADO', 'Palma aberta plana', 'Testa', 'Retilíneo da testa para frente', 'Voltada para si (início) e para cima/frente', 'Leve inclinação de cabeça em agradecimento', true),
('40000000-0000-4000-8000-000000000005', 'POR-FAVOR', 'Palmas unidas ou mão dominante deslizando', 'Centro do peito / espaço neutro', 'Deslizamento suave para frente ou circular curto', 'Palma para cima / para frente', 'Expressão suave de solicitação (sem tensão)', true),
('40000000-0000-4000-8000-000000000006', 'DESCULPA', 'Configuração em "Y"', 'Queixo', 'Toque leve ou fricção suave no queixo', 'Para dentro (voltada ao queixo)', 'Expressão facial de arrependimento/seriedade', true),
('40000000-0000-4000-8000-000000000007', 'NOME', 'Dedos indicador e médio unidos e estendidos', 'Espaço neutro à frente do peito', 'Movimento horizontal curto da esquerda para a direita', 'Para baixo / lateral', 'Neutra na afirmação; sobrancelhas franzidas se perguntar QUAL', true),
('40000000-0000-4000-8000-000000000008', 'SURDO', 'Indicador estendido', 'Orelha -> Boca', 'Arco curto da orelha até os lábios', 'Para dentro', 'Neutra / identitária', true),
('40000000-0000-4000-8000-000000000009', 'OUVINTE', 'Mão aberta fechando os dedos', 'Próximo à orelha', 'Fechamento repetido curto próximo à orelha', 'Para dentro (orelha)', 'Neutra', true),
('40000000-0000-4000-8000-000000000010', 'APRENDER', 'Mão aberta fechando em "S"', 'Testa', 'Fechamento repetido de dedos junto à testa', 'Para dentro (testa)', 'Expressão de atenção/foco', true),
('40000000-0000-4000-8000-000000000011', 'SÁBADO', 'Mão aberta fechando em "S"', 'Boca (queixo superior)', 'Fechamento repetido de dedos junto à boca', 'Para dentro (boca)', 'Neutra', true),
('40000000-0000-4000-8000-000000000012', 'HOJE', 'Mãos abertas / em "G" ou palmas para cima', 'Espaço neutro à frente do tronco', 'Descendente duplo e curto', 'Para cima', 'Neutra', true),
('40000000-0000-4000-8000-000000000013', 'ONTEM', 'Configuração em "L" ou polegar estendido', 'Lateral do ombro/bochecha', 'Arco para trás (acima do ombro)', 'Lateral / para trás', 'Neutra', true),
('40000000-0000-4000-8000-000000000014', 'AMANHÃ', 'Indicador ou dedo médio estendido', 'Lateral da testa/têmpora', 'Retilíneo ou arco projetando-se para frente', 'Para baixo / lateral', 'Neutra', true),
('40000000-0000-4000-8000-000000000015', 'MÃE', 'Polegar na bochecha + beijo no dorso da mão', 'Bochecha -> Dorso da mão', 'Deslizamento descendente + toque', 'Lateral / para baixo', 'Afetiva / neutra', true),
('40000000-0000-4000-8000-000000000016', 'PAI', 'Mão fechando no queixo + beijo no dorso da mão', 'Queixo -> Dorso da mão', 'Fechamento no queixo + toque', 'Para dentro / para baixo', 'Afetiva / neutra', true),
('40000000-0000-4000-8000-000000000017', 'AMIGO', 'Mão em "A" ou palma aberta', 'Centro do peito', 'Toques leves ou movimento circular curto no peito', 'Para dentro (peito)', 'Expressão amigável', true),
('40000000-0000-4000-8000-000000000018', 'AZUL', 'Configurações A-Z-U-L (ou sinal regional)', 'Espaço neutro (altura do ombro)', 'Transição fluida entre letras', 'Para frente', 'Neutra', true),
('40000000-0000-4000-8000-000000000019', 'VERDE', 'Configuração em "V"', 'Dorso da mão não-dominante', 'Deslizamento curto sobre o dorso', 'Para baixo', 'Neutra', true),
('40000000-0000-4000-8000-000000000020', 'AMARELO', 'Indicador estendido', 'Ponte do nariz', 'Deslizamento retilíneo para baixo', 'Para dentro', 'Neutra', true),
('40000000-0000-4000-8000-000000000021', 'GOSTAR', 'Palma aberta plana', 'Centro do peito', 'Circular suave no peito', 'Para dentro (peito)', 'Expressão positiva (ou negativa se negação)', true),
('40000000-0000-4000-8000-000000000022', 'AJUDAR', 'Mão fechada apoiada na palma aberta', 'Espaço neutro entre emissor e receptor', 'Retilíneo direcional (sujeito -> objeto)', 'Para cima', 'Neutra ou interrogativa conforme frase', true),
('40000000-0000-4000-8000-000000000023', 'PERGUNTAR', 'Indicador estendido dobrando em gancho', 'Espaço neutro', 'Movimento direcional do sujeito ao objeto', 'Para frente / lateral', 'Sobrancelhas franzidas ou erguidas em pergunta', true),
('40000000-0000-4000-8000-000000000024', 'QUERER', 'Dedos curvados em garra leve', 'Espaço neutro à frente do peito', 'Aproximação em direção ao próprio corpo', 'Para cima / para dentro', 'Expressão de intenção (ou negação de cabeça)', true),
('40000000-0000-4000-8000-000000000025', 'IR', 'Indicador estendido (ou mão em "B")', 'Espaço topográfico (origem -> destino)', 'Arco/retilíneo da origem ao destino', 'Para frente / para baixo', 'Olhar acompanha o ponto de destino', true),
('40000000-0000-4000-8000-000000000026', 'TRADUZIR', 'Duas mãos abertas ou em "L"/"V" alternadas', 'Espaço neutro à frente do peito', 'Alternância circular/lateral entre as duas mãos', 'Opostas entre si', 'Expressão de concentração', true),
('40000000-0000-4000-8000-000000000027', 'COMPREENDER', 'Mão fechada abrindo ou indicador tocando têmpora', 'Têmpora / testa', 'Abertura rápida ou toque firme', 'Para dentro', 'Aceno positivo (ou testa franzida se NÃO-ENTENDER)', true),
('40000000-0000-4000-8000-000000000028', 'UNIVERSIDADE', 'Configuração em "U"', 'Espaço neutro à frente do ombro', 'Circular amplo', 'Para frente', 'Neutra', true),
('40000000-0000-4000-8000-000000000029', 'PROFESSOR', 'Configuração em "P"', 'Espaço neutro à frente do peito', 'Alternado ou avanço curto duplo', 'Para frente / lateral', 'Neutra', true),
('40000000-0000-4000-8000-000000000030', 'ESCOLA', 'Palmas unidas em telhado + mãos abertas', 'Espaço neutro à frente do corpo', 'União angular (CASA) + leitura/estudo', 'Opostas / para cima', 'Neutra', true),
('40000000-0000-4000-8000-000000000031', 'BANHEIRO', 'Configuração em "B" (ou variante regional)', 'Antebraço ou espaço neutro', 'Batida leve ou giro curto', 'Para dentro / lateral', 'Interrogativa ao perguntar ONDE BANHEIRO', true),
('40000000-0000-4000-8000-000000000032', 'DOR', 'Dedos flexionados / configuração em "F"', 'Região do corpo afetada (ou espaço neutro)', 'Vibração rápida / oscilação curta', 'Voltada para o local', 'Expressão facial de desconforto/dor', true)
ON CONFLICT (dictionary_entry_id) DO NOTHING;

-- ============================================================================
-- 5. EXERCÍCIOS INTERATIVOS E OPÇÕES (cobrem os 4 cursos)
-- ============================================================================
INSERT INTO exercises (
    id, lesson_id, dictionary_entry_id, exercise_type, prompt, show_gloss_hint, display_order, config_json
) VALUES
-- Básico U1 L1
('50000000-0000-4000-8000-000000000001', '30000000-0000-4000-8000-000000001101', NULL, 'communicative_situation',
 'Sobre o estatuto linguístico da Libras, qual afirmação é linguisticamente correta?', false, 1, '{}'::jsonb),
('50000000-0000-4000-8000-000000000002', '30000000-0000-4000-8000-000000001101', NULL, 'sign_in_context',
 'Qual prática prejudica a naturalidade da comunicação por tentar reproduzir palavra por palavra a ordem do português?', false, 2, '{}'::jsonb),

-- Básico U1 L2
('50000000-0000-4000-8000-000000000003', '30000000-0000-4000-8000-000000001102', NULL, 'communicative_situation',
 'Você está conversando com uma pessoa surda com mediação de um intérprete (TILS). Para quem você deve direcionar seu olhar e suas falas?', false, 1, '{}'::jsonb),
('50000000-0000-4000-8000-000000000004', '30000000-0000-4000-8000-000000001102', NULL, 'communicative_situation',
 'Como chamar a atenção de uma pessoa surda que está de costas de maneira respeitosa?', false, 2, '{}'::jsonb),

-- Básico U1 L3
('50000000-0000-4000-8000-000000000005', '30000000-0000-4000-8000-000000001103', NULL, 'sign_in_context',
 'Qual instrumento legal reconheceu a Libras como meio legal de comunicação e expressão no Brasil em 2002?', false, 1, '{}'::jsonb),

-- Básico U2 L1
('50000000-0000-4000-8000-000000000006', '30000000-0000-4000-8000-000000001201', '40000000-0000-4000-8000-000000000010', 'parameter_identification',
 'Os sinais APRENDER (na testa) e SÁBADO (na boca) possuem a mesma Configuração de Mão e Movimento. Qual parâmetro muda o significado entre eles?', true, 1, '{}'::jsonb),
('50000000-0000-4000-8000-000000000007', '30000000-0000-4000-8000-000000001201', NULL, 'parameter_identification',
 'O que define o parâmetro Configuração de Mão (CM)?', false, 2, '{}'::jsonb),

-- Básico U2 L2
('50000000-0000-4000-8000-000000000008', '30000000-0000-4000-8000-000000001202', NULL, 'non_manual_expression',
 'Qual é a função principal das Expressões Não Manuais (ENM) na Libras?', false, 1, '{}'::jsonb),

-- Básico U2 L3
('50000000-0000-4000-8000-000000000009', '30000000-0000-4000-8000-000000001203', NULL, 'communicative_situation',
 'Em qual situação o uso da datilologia (alfabeto manual) é realmente adequado?', false, 1, '{}'::jsonb),

-- Básico U3 L1
('50000000-0000-4000-8000-000000000010', '30000000-0000-4000-8000-000000001301', '40000000-0000-4000-8000-000000000004', 'parameter_identification',
 'Onde é articulado o sinal de OBRIGADO e qual é a trajetória inicial?', true, 1, '{}'::jsonb),
('50000000-0000-4000-8000-000000000011', '30000000-0000-4000-8000-000000001301', '40000000-0000-4000-8000-000000000002', 'non_manual_expression',
 'Ao sinalizar TUDO-BEM como pergunta para um colega, qual ENM deve acompanhar o sinal?', true, 2, '{}'::jsonb),

-- Básico U3 L2
('50000000-0000-4000-8000-000000000012', '30000000-0000-4000-8000-000000001302', '40000000-0000-4000-8000-000000000008', 'sign_meaning_match',
 'Qual sinal é articulado em arco da orelha até a boca para expressar identidade linguística?', false, 1, '{}'::jsonb),

-- Básico U3 L3
('50000000-0000-4000-8000-000000000013', '30000000-0000-4000-8000-000000001303', '40000000-0000-4000-8000-000000000013', 'parameter_identification',
 'Na linha do tempo espacial da Libras, para qual direção aponta o movimento do sinal ONTEM?', true, 1, '{}'::jsonb),

-- Básico U4 L1
('50000000-0000-4000-8000-000000000014', '30000000-0000-4000-8000-000000001401', '40000000-0000-4000-8000-000000000015', 'sign_in_context',
 'Como muitos sinais tradicionais de parentesco (como MÃE e PAI) distinguem gênero em Libras?', true, 1, '{}'::jsonb),

-- Básico U4 L2
('50000000-0000-4000-8000-000000000015', '30000000-0000-4000-8000-000000001402', '40000000-0000-4000-8000-000000000020', 'parameter_identification',
 'Qual é o Ponto de Articulação do sinal AMARELO?', true, 1, '{}'::jsonb),

-- Básico U4 L3 (Checkpoint)
('50000000-0000-4000-8000-000000000016', '30000000-0000-4000-8000-000000001403', NULL, 'structure_ordering',
 'Ordene as glosas para formar uma apresentação pessoal natural em Libras ("Oi, meu nome é Ana, sou ouvinte"):', false, 1,
 '{"tokens":["OI","MEU-NOME","A-N-A","EU","OUVINTE"],"accepted_orders":[["OI","MEU-NOME","A-N-A","EU","OUVINTE"]],"feedback_correct":"Excelente! A ordem inicia com o cumprimento, informa o nome em datilologia e apresenta sua condição.","feedback_incorrect":"Dica: comece pelo cumprimento (OI), depois MEU-NOME + datilologia e finalize com EU OUVINTE."}'::jsonb),

-- Intermediário U1 L1
('50000000-0000-4000-8000-000000000017', '30000000-0000-4000-8000-000000002101', NULL, 'structure_ordering',
 'Organize os sinais na estrutura Tópico–Comentário para expressar "Eu já li o livro":', false, 1,
 '{"tokens":["LIVRO","EU","JÁ","LER"],"accepted_orders":[["LIVRO","EU","JÁ","LER"]],"feedback_correct":"Muito bem! Na topicalização, o tema em foco (LIVRO) vem à frente seguido do comentário (EU JÁ LER).","feedback_incorrect":"Na estrutura Tópico–Comentário, posicione primeiro o tema em foco (LIVRO) e depois quem realizou a ação (EU JÁ LER)."}'::jsonb),

-- Intermediário U1 L2
('50000000-0000-4000-8000-000000000018', '30000000-0000-4000-8000-000000002102', NULL, 'non_manual_expression',
 'Em uma pergunta com pronome interrogativo (ex.: "ONDE você mora?"), qual expressão facial é gramaticalmente esperada?', false, 1, '{}'::jsonb),

-- Intermediário U1 L3
('50000000-0000-4000-8000-000000000019', '30000000-0000-4000-8000-000000002103', NULL, 'structure_ordering',
 'Ordene os sinais para expressar corretamente no passado: "Ontem eu fui à escola":', false, 1,
 '{"tokens":["ONTEM","EU","IR","ESCOLA"],"accepted_orders":[["ONTEM","EU","IR","ESCOLA"]],"feedback_correct":"Perfeito! Como os verbos não se conjugam em tempo, o advérbio ONTEM vem no início para situar toda a frase no passado.","feedback_incorrect":"Coloque o marcador temporal (ONTEM) no início da frase antes de EU IR ESCOLA."}'::jsonb),

-- Intermediário U2 L1
('50000000-0000-4000-8000-000000000020', '30000000-0000-4000-8000-000000002201', '40000000-0000-4000-8000-000000000021', 'sign_in_context',
 'Por que o verbo GOSTAR é classificado como verbo simples (sem concordância)?', true, 1, '{}'::jsonb),

-- Intermediário U2 L2
('50000000-0000-4000-8000-000000000021', '30000000-0000-4000-8000-000000002202', '40000000-0000-4000-8000-000000000022', 'parameter_identification',
 'Se você sinaliza AJUDAR partindo do interlocutor (VOCÊ) até o seu próprio peito (EU), qual é o significado?', true, 1, '{}'::jsonb),

-- Intermediário U2 L3
('50000000-0000-4000-8000-000000000022', '30000000-0000-4000-8000-000000002203', '40000000-0000-4000-8000-000000000025', 'sign_in_context',
 'Nos verbos espaciais como IR, o que determina o ponto inicial e o ponto final do movimento?', true, 1, '{}'::jsonb),

-- Intermediário U3 L1
('50000000-0000-4000-8000-000000000023', '30000000-0000-4000-8000-000000002301', NULL, 'communicative_situation',
 'Qual é a função de apontar para um ponto fixo no espaço neutro após apresentar uma pessoa ausente?', false, 1, '{}'::jsonb),

-- Intermediário U3 L2
('50000000-0000-4000-8000-000000000024', '30000000-0000-4000-8000-000000002302', NULL, 'sign_in_context',
 'Na Libras, o que são Classificadores (CL)?', false, 1, '{}'::jsonb),

-- Intermediário U3 L3
('50000000-0000-4000-8000-000000000025', '30000000-0000-4000-8000-000000002303', NULL, 'non_manual_expression',
 'Ao combinar negação com o verbo QUERER (QUERER-NÃO), o que reforça a construção negativa?', false, 1, '{}'::jsonb),

-- Avançado U1 L1
('50000000-0000-4000-8000-000000000026', '30000000-0000-4000-8000-000000003101', NULL, 'sign_in_context',
 'Qual afirmação distingue corretamente iconicidade e arbitrariedade na Libras?', false, 1, '{}'::jsonb),

-- Avançado U1 L2
('50000000-0000-4000-8000-000000000027', '30000000-0000-4000-8000-000000003102', '40000000-0000-4000-8000-000000000019', 'communicative_situation',
 'Você percebe que um sinalizante de outro estado usa uma variante diferente para VERDE ou BANHEIRO. Qual postura linguística está correta?', true, 1, '{}'::jsonb),

-- Avançado U1 L3
('50000000-0000-4000-8000-000000000028', '30000000-0000-4000-8000-000000003103', NULL, 'communicative_situation',
 'Em uma palestra acadêmica em Libras (registro formal), o que se espera da sinalização?', false, 1, '{}'::jsonb),

-- Avançado U2 L1
('50000000-0000-4000-8000-000000000029', '30000000-0000-4000-8000-000000003201', NULL, 'sign_in_context',
 'Como funciona o recurso discursivo de Role-Shift (mudança de perspectiva) em narrativas em Libras?', false, 1, '{}'::jsonb),

-- Avançado U2 L2
('50000000-0000-4000-8000-000000000030', '30000000-0000-4000-8000-000000003202', '40000000-0000-4000-8000-000000000026', 'communicative_situation',
 'Ao traduzir uma frase do português para a Libras, qual princípio deve orientar o tradutor?', true, 1, '{}'::jsonb),

-- Avançado U2 L3
('50000000-0000-4000-8000-000000000031', '30000000-0000-4000-8000-000000003203', '40000000-0000-4000-8000-000000000027', 'non_manual_expression',
 'Como expressar "não compreendi" de forma natural em Libras sem usar um sinal separado para NÃO?', true, 1, '{}'::jsonb),

-- Aplicada U1 L1
('50000000-0000-4000-8000-000000000032', '30000000-0000-4000-8000-000000004101', NULL, 'communicative_situation',
 'Um usuário surdo chega ao balcão de atendimento e você ainda está no nível básico. Qual conduta é mais inclusiva?', false, 1, '{}'::jsonb),

-- Aplicada U1 L2
('50000000-0000-4000-8000-000000000033', '30000000-0000-4000-8000-000000004102', '40000000-0000-4000-8000-000000000031', 'communicative_situation',
 'Ao indicar onde fica o BANHEIRO em um prédio público, o que torna a orientação espacial clara em Libras?', true, 1, '{}'::jsonb),

-- Aplicada U1 L3
('50000000-0000-4000-8000-000000000034', '30000000-0000-4000-8000-000000004103', '40000000-0000-4000-8000-000000000032', 'parameter_identification',
 'No sinal de DOR, como o sinalizante indica exatamente onde sente desconforto?', true, 1, '{}'::jsonb),

-- Aplicada U2 L1
('50000000-0000-4000-8000-000000000035', '30000000-0000-4000-8000-000000004201', '40000000-0000-4000-8000-000000000029', 'parameter_identification',
 'Qual configuração de mão caracteriza o sinal de PROFESSOR?', true, 1, '{}'::jsonb),

-- Aplicada U2 L2
('50000000-0000-4000-8000-000000000036', '30000000-0000-4000-8000-000000004202', NULL, 'communicative_situation',
 'Em uma aula universitária com estudante surdo e intérprete (TILS), qual prática do docente favorece a acessibilidade?', false, 1, '{}'::jsonb),

-- Aplicada U2 L3
('50000000-0000-4000-8000-000000000037', '30000000-0000-4000-8000-000000004203', '40000000-0000-4000-8000-000000000028', 'structure_ordering',
 'Ordene os sinais para comunicar "Hoje temos aula na universidade":', false, 1,
 '{"tokens":["HOJE","TER","AULA","UNIVERSIDADE"],"accepted_orders":[["HOJE","TER","AULA","UNIVERSIDADE"]],"feedback_correct":"Ótimo! O marcador temporal HOJE inicia a frase situando o evento acadêmico.","feedback_incorrect":"Comece com o marcador temporal (HOJE), seguido de TER AULA UNIVERSIDADE."}'::jsonb)
ON CONFLICT (id) DO NOTHING;

-- Opções de múltipla escolha (3 opções por exercício de múltipla escolha, com explicação em todas)
INSERT INTO exercise_options (id, exercise_id, option_text, is_correct, feedback_explanation, display_order) VALUES
-- Ex 1
('60000000-0000-4000-8000-000000000101', '50000000-0000-4000-8000-000000000001', 'É uma língua natural brasileira de modalidade viso-espacial com gramática própria.', true, 'Correto! A Libras possui fonologia, morfologia, sintaxe e semântica próprias, reconhecida pela Lei 10.436/2002.', 1),
('60000000-0000-4000-8000-000000000102', '50000000-0000-4000-8000-000000000001', 'É uma linguagem universal usada igualmente por surdos de todos os países.', false, 'Incorreto. Cada país possui sua língua de sinais (ex.: Libras no Brasil, ASL nos EUA, LGP em Portugal).', 2),
('60000000-0000-4000-8000-000000000103', '50000000-0000-4000-8000-000000000001', 'É apenas uma adaptação mímica da língua portuguesa falada.', false, 'Incorreto. A Libras não deriva do português e possui estrutura sintática independente.', 3),

-- Ex 2
('60000000-0000-4000-8000-000000000201', '50000000-0000-4000-8000-000000000002', 'Português sinalizado.', true, 'Correto! O português sinalizado sobrepõe léxico de sinais à sintaxe do português, quebrando a gramática espacial da Libras.', 1),
('60000000-0000-4000-8000-000000000202', '50000000-0000-4000-8000-000000000002', 'Topicalização.', false, 'Incorreto. A topicalização é uma estrutura gramatical legítima e muito usada na Libras.', 2),
('60000000-0000-4000-8000-000000000203', '50000000-0000-4000-8000-000000000002', 'Datilologia de nomes próprios.', false, 'Incorreto. A datilologia de nomes próprios é um recurso adequado e esperado.', 3),

-- Ex 3
('60000000-0000-4000-8000-000000000301', '50000000-0000-4000-8000-000000000003', 'Diretamente para a pessoa surda.', true, 'Correto! O intérprete é o canal linguístico; o vínculo comunicativo e o olhar devem ser direcionados à pessoa surda.', 1),
('60000000-0000-4000-8000-000000000302', '50000000-0000-4000-8000-000000000003', 'Exclusivamente para o intérprete.', false, 'Incorreto. Falar olhando só para o intérprete ("diga a ele...") exclui a pessoa surda da interação.', 2),
('60000000-0000-4000-8000-000000000303', '50000000-0000-4000-8000-000000000003', 'Para o chão, para evitar desconforto visual.', false, 'Incorreto. Na cultura surda, o contato visual é fundamental para manter a comunicação.', 3),

-- Ex 4
('60000000-0000-4000-8000-000000000401', '50000000-0000-4000-8000-000000000004', 'Dar um leve toque no ombro ou braço e aguardar o contato visual.', true, 'Correto! Um toque suave no ombro/braço (ou acenar no campo de visão) é a forma respeitosa e culturalmente adequada.', 1),
('60000000-0000-4000-8000-000000000402', '50000000-0000-4000-8000-000000000004', 'Gritar mais alto ou bater palmas forte atrás dela.', false, 'Incorreto. Além de ineficaz para pessoas surdas, pode assustar ou parecer hostil.', 2),
('60000000-0000-4000-8000-000000000403', '50000000-0000-4000-8000-000000000004', 'Puxar a pessoa pelo braço bruscamente.', false, 'Incorreto. O contato deve ser sempre leve e respeitoso.', 3),

-- Ex 5
('60000000-0000-4000-8000-000000000501', '50000000-0000-4000-8000-000000000005', 'Lei Federal nº 10.436/2002.', true, 'Correto! A Lei nº 10.436/2002 reconheceu a Libras e foi regulamentada em 2005 pelo Decreto nº 5.626.', 1),
('60000000-0000-4000-8000-000000000502', '50000000-0000-4000-8000-000000000005', 'Código de Defesa do Consumidor.', false, 'Incorreto. O reconhecimento legal da Libras ocorreu especificamente pela Lei nº 10.436/2002.', 2),
('60000000-0000-4000-8000-000000000503', '50000000-0000-4000-8000-000000000005', 'Lei de Diretrizes Orçamentárias.', false, 'Incorreto. A legislação específica de reconhecimento é a Lei nº 10.436/2002.', 3),

-- Ex 6
('60000000-0000-4000-8000-000000000601', '50000000-0000-4000-8000-000000000006', 'Ponto de Articulação (PA).', true, 'Correto! APRENDER é articulado na testa e SÁBADO próximo à boca; apenas o Ponto de Articulação diferencia esse par mínimo.', 1),
('60000000-0000-4000-8000-000000000602', '50000000-0000-4000-8000-000000000006', 'Configuração de Mão (CM).', false, 'Incorreto. Ambos os sinais usam a mesma Configuração de Mão abrindo e fechando em "S".', 2),
('60000000-0000-4000-8000-000000000603', '50000000-0000-4000-8000-000000000006', 'Orientação da Palma (Or).', false, 'Incorreto. Em ambos os sinais a palma está voltada para dentro; o que muda é o local (testa vs. boca).', 3),

-- Ex 7
('60000000-0000-4000-8000-000000000701', '50000000-0000-4000-8000-000000000007', 'A forma que a mão e os dedos assumem ao realizar o sinal.', true, 'Correto! A CM descreve o formato anatômico das mãos/dedos na execução do sinal.', 1),
('60000000-0000-4000-8000-000000000702', '50000000-0000-4000-8000-000000000007', 'A velocidade com que o sinal se desloca no ar.', false, 'Incorreto. A trajetória e dinâmica correspondem ao parâmetro Movimento (M).', 2),
('60000000-0000-4000-8000-000000000703', '50000000-0000-4000-8000-000000000007', 'A inclinação das sobrancelhas durante uma pergunta.', false, 'Incorreto. Movimentos faciais e corporais pertencem às Expressões Não Manuais (ENM).', 3),

-- Ex 8
('60000000-0000-4000-8000-000000000801', '50000000-0000-4000-8000-000000000008', 'Cumprir funções gramaticais (perguntas, negações, intensidade) além de expressar emoções.', true, 'Correto! As ENM são parte obrigatória da gramática da Libras, distinguindo tipos de frases e intensidades.', 1),
('60000000-0000-4000-8000-000000000802', '50000000-0000-4000-8000-000000000008', 'Servir apenas como enfeite teatral opcional.', false, 'Incorreto. Sem ENM adequadas, uma pergunta ou negação pode ficar ambígua ou agramatical.', 2),
('60000000-0000-4000-8000-000000000803', '50000000-0000-4000-8000-000000000008', 'Substituir completamente o uso das mãos em todos os sinais.', false, 'Incorreto. As ENM atuam de forma simultânea às mãos e ao corpo.', 3),

-- Ex 9
('60000000-0000-4000-8000-000000000901', '50000000-0000-4000-8000-000000000009', 'Para soletrar nomes próprios de pessoas, siglas e termos sem sinal específico.', true, 'Correto! A datilologia serve para nomes próprios, siglas e empréstimos — não deve substituir sinais já existentes.', 1),
('60000000-0000-4000-8000-000000000902', '50000000-0000-4000-8000-000000000009', 'Para soletrar todas as palavras de uma frase em português.', false, 'Incorreto. Soletrar frases inteiras torna a comunicação lenta e ignora o léxico próprio da Libras.', 2),
('60000000-0000-4000-8000-000000000903', '50000000-0000-4000-8000-000000000009', 'Apenas para contar números de 1 a 100.', false, 'Incorreto. Números possuem configurações próprias e não usam o alfabeto manual.', 3),

-- Ex 10
('60000000-0000-4000-8000-000000001001', '50000000-0000-4000-8000-000000000010', 'Na testa, deslocando-se para frente em direção ao interlocutor.', true, 'Correto! OBRIGADO parte da testa com a palma voltada para si e move-se para frente.', 1),
('60000000-0000-4000-8000-000000001002', '50000000-0000-4000-8000-000000000010', 'Atrás da orelha, girando em círculo.', false, 'Incorreto. O ponto de articulação de OBRIGADO é a testa.', 2),
('60000000-0000-4000-8000-000000001003', '50000000-0000-4000-8000-000000000010', 'No joelho, com movimento para baixo.', false, 'Incorreto. O sinal é articulado na testa, dentro do espaço padrão de sinalização.', 3),

-- Ex 11
('60000000-0000-4000-8000-000000001101', '50000000-0000-4000-8000-000000000011', 'Sobrancelhas levemente levantadas com olhar direcionado ao interlocutor.', true, 'Correto! Perguntas Sim/Não em Libras utilizam sobrancelhas levantadas e leve inclinação para frente.', 1),
('60000000-0000-4000-8000-000000001102', '50000000-0000-4000-8000-000000000011', 'Movimento negativo de cabeça para os lados.', false, 'Incorreto. Balançar a cabeça lateralmente indica negação, não pergunta de saudação.', 2),
('60000000-0000-4000-8000-000000001103', '50000000-0000-4000-8000-000000000011', 'Olhos fechados e rosto imóvel.', false, 'Incorreto. O contato visual e a expressão facial interrogativa são essenciais.', 3),

-- Ex 12
('60000000-0000-4000-8000-000000001201', '50000000-0000-4000-8000-000000000012', 'SURDO.', true, 'Correto! O sinal SURDO traça um arco curto da orelha até os lábios.', 1),
('60000000-0000-4000-8000-000000001202', '50000000-0000-4000-8000-000000000012', 'NOME.', false, 'Incorreto. NOME é feito no espaço neutro à frente do peito.', 2),
('60000000-0000-4000-8000-000000001203', '50000000-0000-4000-8000-000000000012', 'HOJE.', false, 'Incorreto. HOJE é articulado no espaço neutro com movimento duplo para baixo.', 3),

-- Ex 13
('60000000-0000-4000-8000-000000001301', '50000000-0000-4000-8000-000000000013', 'Para trás (em direção ao ombro).', true, 'Correto! Na linha do tempo da Libras, o passado fica atrás do corpo, o presente à frente do tronco e o futuro adiante.', 1),
('60000000-0000-4000-8000-000000001302', '50000000-0000-4000-8000-000000000013', 'Para frente (em direção ao interlocutor).', false, 'Incorreto. Movimentos projetados para frente indicam futuro (como AMANHÃ).', 2),
('60000000-0000-4000-8000-000000001303', '50000000-0000-4000-8000-000000000013', 'Para baixo no centro do peito.', false, 'Incorreto. Movimento descendente duplo no espaço neutro marca o presente (HOJE/AGORA).', 3),

-- Ex 14
('60000000-0000-4000-8000-000000001401', '50000000-0000-4000-8000-000000000014', 'Combinando o sinal base com os marcadores de MULHER (bochecha) ou HOMEM (queixo).', true, 'Correto! MÃE e PAI combinam os marcadores de gênero com o sinal de parentesco.', 1),
('60000000-0000-4000-8000-000000001402', '50000000-0000-4000-8000-000000000014', 'Mudando apenas a última vogal em datilologia (-O / -A).', false, 'Incorreto. A Libras não usa desinência de gênero do português; usa marcadores próprios de MULHER/HOMEM.', 2),
('60000000-0000-4000-8000-000000001403', '50000000-0000-4000-8000-000000000014', 'Não existe distinção possível entre mãe e pai.', false, 'Incorreto. A distinção é feita claramente pelos marcadores de gênero.', 3),

-- Ex 15
('60000000-0000-4000-8000-000000001501', '50000000-0000-4000-8000-000000000015', 'Ponte do nariz.', true, 'Correto! AMARELO é realizado com o indicador deslizando para baixo na ponte do nariz.', 1),
('60000000-0000-4000-8000-000000001502', '50000000-0000-4000-8000-000000000015', 'Centro do peito.', false, 'Incorreto. O centro do peito é o PA de sinais como AMIGO ou GOSTAR.', 2),
('60000000-0000-4000-8000-000000001503', '50000000-0000-4000-8000-000000000015', 'Dorso da mão.', false, 'Incorreto. O dorso da mão é usado na variante clássica de VERDE.', 3),

-- Ex 18
('60000000-0000-4000-8000-000000001801', '50000000-0000-4000-8000-000000000018', 'Sobrancelhas franzidas (contraídas).', true, 'Correto! Perguntas Q-U (quem, onde, quando, por quê, qual) exigem sobrancelhas franzidas.', 1),
('60000000-0000-4000-8000-000000001802', '50000000-0000-4000-8000-000000000018', 'Sorriso largo sem movimento de sobrancelhas.', false, 'Incorreto. Perguntas Q-U dependem da marcação facial de sobrancelhas franzidas.', 2),
('60000000-0000-4000-8000-000000001803', '50000000-0000-4000-8000-000000000018', 'Cabeça inclinada para trás com olhos fechados.', false, 'Incorreto. O contato visual deve permanecer ativo durante a pergunta.', 3),

-- Ex 20
('60000000-0000-4000-8000-000000002001', '50000000-0000-4000-8000-000000000020', 'Porque é articulado no peito e não se direciona no espaço entre sujeito e objeto.', true, 'Correto! Verbos ancorados no corpo não flexionam direcionalmente, exigindo pronomes explícitos.', 1),
('60000000-0000-4000-8000-000000002002', '50000000-0000-4000-8000-000000000020', 'Porque não pode ser usado em frases negativas.', false, 'Incorreto. Ele pode ser negado normalmente (inclusive com forma negativa incorporada).', 2),
('60000000-0000-4000-8000-000000002003', '50000000-0000-4000-8000-000000000020', 'Porque só existe no tempo futuro.', false, 'Incorreto. O tempo é indicado por advérbios temporais no discurso.', 3),

-- Ex 21
('60000000-0000-4000-8000-000000002101', '50000000-0000-4000-8000-000000000021', '"Você me ajuda".', true, 'Correto! Em verbos com concordância, o ponto inicial marca o sujeito (VOCÊ) e o ponto final marca o objeto (EU).', 1),
('60000000-0000-4000-8000-000000002102', '50000000-0000-4000-8000-000000000021', '"Eu ajudo você".', false, 'Incorreto. "Eu ajudo você" partiria do seu peito em direção ao interlocutor.', 2),
('60000000-0000-4000-8000-000000002103', '50000000-0000-4000-8000-000000000021', '"Ninguém ajudou".', false, 'Incorreto. A direção entre os pontos indica exatamente os participantes da ação.', 3),

-- Ex 22
('60000000-0000-4000-8000-000000002201', '50000000-0000-4000-8000-000000000022', 'Os locais físicos ou pontos topográficos estabelecidos no espaço.', true, 'Correto! Verbos espaciais concordam com localizações (origem -> destino) no espaço.', 1),
('60000000-0000-4000-8000-000000002202', '50000000-0000-4000-8000-000000000022', 'A primeira letra da palavra em português.', false, 'Incorreto. A trajetória espacial representa o deslocamento real ou topográfico, não soletração.', 2),
('60000000-0000-4000-8000-000000002203', '50000000-0000-4000-8000-000000000022', 'Sempre o lado direito do corpo.', false, 'Incorreto. Os pontos variam conforme o mapa espacial construído no discurso.', 3),

-- Ex 23
('60000000-0000-4000-8000-000000002301', '50000000-0000-4000-8000-000000000023', 'Ancorar o referente naquele ponto para retomá-lo por apontamento e concordância verbal.', true, 'Correto! Isso garante coesão referencial sem precisar repetir o nome da pessoa a todo momento.', 1),
('60000000-0000-4000-8000-000000002302', '50000000-0000-4000-8000-000000000023', 'Indicar que a pessoa está exatamente atrás da parede.', false, 'Incorreto. No espaço neutro, o apontamento cria um referente discursivo abstrato.', 2),
('60000000-0000-4000-8000-000000002303', '50000000-0000-4000-8000-000000000023', 'Encerrar a conversa imediatamente.', false, 'Incorreto. É um mecanismo de coesão pronominal e verbal.', 3),

-- Ex 24
('60000000-0000-4000-8000-000000002401', '50000000-0000-4000-8000-000000000024', 'Configurações de mão que representam classes de entidades descrevendo forma, tamanho e movimento.', true, 'Correto! Classificadores descrevem visualmente seres, objetos, superfícies e trajetórias.', 1),
('60000000-0000-4000-8000-000000002402', '50000000-0000-4000-8000-000000000024', 'Notas numéricas atribuídas a provas escolares.', false, 'Incorreto. Em linguística das línguas de sinais, classificadores são morfemas visuais descritivos.', 2),
('60000000-0000-4000-8000-000000002403', '50000000-0000-4000-8000-000000000024', 'Siglas soletradas com as duas mãos.', false, 'Incorreto. Siglas soletradas pertencem à datilologia, não aos classificadores.', 3),

-- Ex 25
('60000000-0000-4000-8000-000000002501', '50000000-0000-4000-8000-000000000025', 'Aceno negativo de cabeça e expressão facial correspondente simultâneos.', true, 'Correto! A ENM negativa acompanha a incorporação da negação no verbo.', 1),
('60000000-0000-4000-8000-000000002502', '50000000-0000-4000-8000-000000000025', 'Aceno afirmativo com sorriso aberto.', false, 'Incorreto. O movimento de cabeça deve concordar com o sentido negativo.', 2),
('60000000-0000-4000-8000-000000002503', '50000000-0000-4000-8000-000000000025', 'Soletrar N-Ã-O após o verbo.', false, 'Incorreto. A negação incorporada dispensa soletração.', 3),

-- Ex 26
('60000000-0000-4000-8000-000000002601', '50000000-0000-4000-8000-000000000026', 'Sinais icônicos evocam traços visuais do referente, mas continuam convencionais e distintos entre países.', true, 'Correto! Mesmo sinais icônicos passam pelas regras fonológicas de cada língua de sinais.', 1),
('60000000-0000-4000-8000-000000002602', '50000000-0000-4000-8000-000000000026', 'Todo sinal da Libras é icônico e transparente para qualquer ouvinte.', false, 'Incorreto. Muitos sinais são arbitrários (como SÁBADO ou POR-FAVOR) e exigem aprendizagem.', 2),
('60000000-0000-4000-8000-000000002603', '50000000-0000-4000-8000-000000000026', 'Sinais arbitrários são erros gramaticais.', false, 'Incorreto. A arbitrariedade é característica natural de todas as línguas humanas.', 3),

-- Ex 27
('60000000-0000-4000-8000-000000002701', '50000000-0000-4000-8000-000000000027', 'Reconhecer como variação regional legítima da Libras no Brasil.', true, 'Correto! A Libras possui regionalismos naturais, assim como o português falado.', 1),
('60000000-0000-4000-8000-000000002702', '50000000-0000-4000-8000-000000000027', 'Corrigir a pessoa dizendo que só existe um sinal oficial no país.', false, 'Incorreto. Variantes regionais fazem parte da diversidade linguística da comunidade surda.', 2),
('60000000-0000-4000-8000-000000002703', '50000000-0000-4000-8000-000000000027', 'Assumir que a pessoa está usando língua estrangeira.', false, 'Incorreto. São variantes lexicais dentro da própria Libras brasileira.', 3),

-- Ex 28
('60000000-0000-4000-8000-000000002801', '50000000-0000-4000-8000-000000000028', 'Sinalização mais ampla, articulada com clareza e escolha lexical formal.', true, 'Correto! O registro formal amplia a clareza visual para o público e evita gírias restritas.', 1),
('60000000-0000-4000-8000-000000002802', '50000000-0000-4000-8000-000000000028', 'Sinalização acelerada com uma só mão no bolso.', false, 'Incorreto. Isso prejudica a visibilidade e a formalidade do discurso.', 2),
('60000000-0000-4000-8000-000000002803', '50000000-0000-4000-8000-000000000028', 'Uso exclusivo de datilologia do início ao fim.', false, 'Incorreto. A palestra deve usar toda a riqueza sintática e lexical da Libras.', 3),

-- Ex 29
('60000000-0000-4000-8000-000000002901', '50000000-0000-4000-8000-000000000029', 'O sinalizante gira sutilmente ombros, olhar e ENM para alternar entre personagens.', true, 'Correto! O role-shift encena o discurso direto de cada participante mantendo os pontos espaciais.', 1),
('60000000-0000-4000-8000-000000002902', '50000000-0000-4000-8000-000000000029', 'O sinalizante troca de cadeira física a cada frase.', false, 'Incorreto. A mudança de perspectiva ocorre pela rotação sutil de tronco, olhar e expressão.', 2),
('60000000-0000-4000-8000-000000002903', '50000000-0000-4000-8000-000000000029', 'É proibido em narrativas em Libras.', false, 'Incorreto. É um dos recursos narrativos mais característicos e coesos da língua.', 3),

-- Ex 30
('60000000-0000-4000-8000-000000003001', '50000000-0000-4000-8000-000000000030', 'Buscar equivalência de sentido e estrutura visual, evitando tradução literal palavra por sinal.', true, 'Correto! Traduzir sentidos e contextos respeita a gramática viso-espacial da Libras.', 1),
('60000000-0000-4000-8000-000000003002', '50000000-0000-4000-8000-000000000030', 'Traduzir cada preposição e artigo do português literalmente.', false, 'Incorreto. Isso produz português sinalizado e reduz a compreensão.', 2),
('60000000-0000-4000-8000-000000003003', '50000000-0000-4000-8000-000000000030', 'Omitir informações importantes para encurtar a frase.', false, 'Incorreto. A tradução deve preservar integralmente o conteúdo semântico.', 3),

-- Ex 31
('60000000-0000-4000-8000-000000003101', '50000000-0000-4000-8000-000000000031', 'Executar COMPREENDER/ENTENDER acompanhado de ENM negativa (aceno negativo de cabeça e sobrancelhas franzidas).', true, 'Correto! A negação gramatical pela ENM transforma o sentido diretamente.', 1),
('60000000-0000-4000-8000-000000003102', '50000000-0000-4000-8000-000000000031', 'Balançar a cabeça afirmativamente enquanto sorri.', false, 'Incorreto. Isso indicaria compreensão positiva.', 2),
('60000000-0000-4000-8000-000000003103', '50000000-0000-4000-8000-000000000031', 'Falar em voz alta sem usar as mãos.', false, 'Incorreto. A comunicação deve permanecer acessível visualmente.', 3),

-- Ex 32
('60000000-0000-4000-8000-000000003201', '50000000-0000-4000-8000-000000000032', 'Manter contato visual, sinalizar OI / POSSO AJUDAR? e pedir DEVAGAR POR-FAVOR ou apoiar-se em texto se precisar.', true, 'Correto! Acolhimento visual calmo e cooperativo garante dignidade e acessibilidade.', 1),
('60000000-0000-4000-8000-000000003202', '50000000-0000-4000-8000-000000000032', 'Mandar a pessoa voltar outro dia porque não há ninguém que fale.', false, 'Incorreto. Recusar atendimento fere o direito de acessibilidade.', 2),
('60000000-0000-4000-8000-000000003203', '50000000-0000-4000-8000-000000000032', 'Falar gritando e articulando os lábios exageradamente.', false, 'Incorreto. Leitura labial é limitada e gritar não resolve.', 3),

-- Ex 33
('60000000-0000-4000-8000-000000003301', '50000000-0000-4000-8000-000000000033', 'Sinalizar BANHEIRO seguido de direcionamento espacial (direita/esquerda/corredor) acompanhado pelo olhar.', true, 'Correto! O mapa espacial visual facilita a localização imediata.', 1),
('60000000-0000-4000-8000-000000003302', '50000000-0000-4000-8000-000000000033', 'Soletrar "V-I-R-E-A-D-I-R-E-I-T-A" mantendo as mãos imóveis.', false, 'Incorreto. A orientação espacial em Libras usa o espaço e apontamentos claros.', 2),
('60000000-0000-4000-8000-000000003303', '50000000-0000-4000-8000-000000000033', 'Apontar para cima para qualquer direção.', false, 'Incorreto. O apontamento deve corresponder ao trajeto real.', 3),

-- Ex 34
('60000000-0000-4000-8000-000000003401', '50000000-0000-4000-8000-000000000034', 'Articulando a vibração próxima à região do corpo afetada e modulando a intensidade pela ENM.', true, 'Correto! O Ponto de Articulação localiza a dor e a expressão facial mostra a intensidade.', 1),
('60000000-0000-4000-8000-000000003402', '50000000-0000-4000-8000-000000000034', 'Soletrando o nome científico em latim do órgão.', false, 'Incorreto. A localização corporal direta é imediata e compreensível.', 2),
('60000000-0000-4000-8000-000000003403', '50000000-0000-4000-8000-000000000034', 'Mantendo o rosto completamente neutro para qualquer dor.', false, 'Incorreto. A ENM comunica a gravidade/intensidade do desconforto.', 3),

-- Ex 35
('60000000-0000-4000-8000-000000003501', '50000000-0000-4000-8000-000000000035', 'Configuração em "P" à frente do peito.', true, 'Correto! PROFESSOR utiliza a configuração "P" com movimento curto à frente do peito.', 1),
('60000000-0000-4000-8000-000000003502', '50000000-0000-4000-8000-000000000035', 'Configuração em "Y" no queixo.', false, 'Incorreto. Configuração em "Y" no queixo é o sinal de DESCULPA.', 2),
('60000000-0000-4000-8000-000000003503', '50000000-0000-4000-8000-000000000035', 'Configuração em "L" atrás do ombro.', false, 'Incorreto. Esse movimento corresponde a ONTEM.', 3),

-- Ex 36
('60000000-0000-4000-8000-000000003601', '50000000-0000-4000-8000-000000000036', 'Enviar slides com antecedência ao TILS, evitar falar de costas para o quadro e usar recursos visuais.', true, 'Correto! Essas práticas permitem interpretação precisa e acompanhamento simultâneo pelo estudante surdo.', 1),
('60000000-0000-4000-8000-000000003602', '50000000-0000-4000-8000-000000000036', 'Apagar todas as luzes da sala durante toda a explicação.', false, 'Incorreto. Sem iluminação mínima sobre o intérprete, o aluno surdo fica impedido de ver a sinalização.', 2),
('60000000-0000-4000-8000-000000003603', '50000000-0000-4000-8000-000000000036', 'Falar o mais rápido possível para economizar tempo.', false, 'Incorreto. Pausas visuais são fundamentais para que o estudante alterne o olhar entre lousa e TILS.', 3)
ON CONFLICT (id) DO NOTHING;
