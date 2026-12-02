#!/usr/bin/env python3
"""
Gera o Relatório Final do projeto Sinaliza estritamente formatado segundo as normas
ABNT vigentes (NBR 14724, NBR 6023:2018, NBR 6024:2012, NBR 6027:2012, NBR 6028:2021,
NBR 10520:2023) e o modelo da disciplina Software Educativo (UESB).
"""

import os
import subprocess
from docx import Document
from docx.enum.section import WD_ORIENT
from docx.enum.table import WD_TABLE_ALIGNMENT
from docx.enum.text import WD_ALIGN_PARAGRAPH
from docx.oxml import OxmlElement, parse_xml
from docx.oxml.ns import nsdecls, qn
from docx.shared import Cm, Pt, RGBColor


def set_cell_shading(cell, fill_hex: str) -> None:
    shading = parse_xml(f'<w:shd {nsdecls("w")} w:fill="{fill_hex}"/>')
    cell._tc.get_or_add_tcPr().append(shading)


def set_cell_margins(cell, top=70, bottom=70, left=110, right=110) -> None:
    tcPr = cell._tc.get_or_add_tcPr()
    tcMar = OxmlElement("w:tcMar")
    for m, val in [("top", top), ("bottom", bottom), ("left", left), ("right", right)]:
        node = OxmlElement(f"w:{m}")
        node.set(qn("w:w"), str(val))
        node.set(qn("w:type"), "dxa")
        tcMar.append(node)
    tcPr.append(tcMar)


def remove_table_borders(table) -> None:
    tblPr = table._tbl.tblPr
    borders = parse_xml(
        f'<w:tblBorders {nsdecls("w")}>'
        '<w:top w:val="none" w:sz="0" w:space="0" w:color="auto"/>'
        '<w:left w:val="none" w:sz="0" w:space="0" w:color="auto"/>'
        '<w:bottom w:val="none" w:sz="0" w:space="0" w:color="auto"/>'
        '<w:right w:val="none" w:sz="0" w:space="0" w:color="auto"/>'
        '<w:insideH w:val="none" w:sz="0" w:space="0" w:color="auto"/>'
        '<w:insideV w:val="none" w:sz="0" w:space="0" w:color="auto"/>'
        "</w:tblBorders>"
    )
    tblPr.append(borders)


def add_page_number_field(run) -> None:
    fldChar1 = parse_xml(r'<w:fldChar %s w:fldCharType="begin"/>' % nsdecls("w"))
    instrText = parse_xml(r'<w:instrText %s xml:space="preserve"> PAGE </w:instrText>' % nsdecls("w"))
    fldChar2 = parse_xml(r'<w:fldChar %s w:fldCharType="separate"/>' % nsdecls("w"))
    fldChar3 = parse_xml(r'<w:fldChar %s w:fldCharType="end"/>' % nsdecls("w"))
    run._r.append(fldChar1)
    run._r.append(instrText)
    run._r.append(fldChar2)
    run._r.append(fldChar3)


def set_section_page_start(section, start_num: int) -> None:
    sectPr = section._sectPr
    pgNumType = sectPr.find(qn("w:pgNumType"))
    if pgNumType is None:
        pgNumType = OxmlElement("w:pgNumType")
        sectPr.append(pgNumType)
    pgNumType.set(qn("w:start"), str(start_num))


def clear_section_page_start(section) -> None:
    sectPr = section._sectPr
    pgNumType = sectPr.find(qn("w:pgNumType"))
    if pgNumType is not None:
        sectPr.remove(pgNumType)


def configure_styles(doc: Document) -> None:
    normal = doc.styles["Normal"]
    normal.font.name = "Times New Roman"
    normal.font.size = Pt(12)
    normal.font.color.rgb = RGBColor(0x00, 0x00, 0x00)
    normal.paragraph_format.line_spacing = 1.5
    normal.paragraph_format.first_line_indent = Cm(1.25)
    normal.paragraph_format.space_before = Pt(0)
    normal.paragraph_format.space_after = Pt(0)
    normal.paragraph_format.alignment = WD_ALIGN_PARAGRAPH.JUSTIFY

    for level, size, bold in [(1, 12, True), (2, 12, True), (3, 12, True)]:
        st = doc.styles[f"Heading {level}"]
        st.font.name = "Times New Roman"
        st.font.size = Pt(size)
        st.font.bold = bold
        st.font.color.rgb = RGBColor(0x00, 0x00, 0x00)
        st.paragraph_format.first_line_indent = Cm(0)
        st.paragraph_format.line_spacing = 1.5
        st.paragraph_format.space_before = Pt(18 if level == 1 else 12)
        st.paragraph_format.space_after = Pt(12 if level == 1 else 6)
        st.paragraph_format.keep_with_next = True


def configure_section_abnt(section, show_page_number: bool = False, start_page: int | None = None) -> None:
    section.orientation = WD_ORIENT.PORTRAIT
    section.page_width = Cm(21.0)
    section.page_height = Cm(29.7)
    section.top_margin = Cm(3.0)
    section.left_margin = Cm(3.0)
    section.bottom_margin = Cm(2.0)
    section.right_margin = Cm(2.0)
    section.header_distance = Cm(2.0)
    section.footer_distance = Cm(2.0)

    if start_page is not None:
        set_section_page_start(section, start_page)
    else:
        clear_section_page_start(section)

    header = section.header
    header.is_linked_to_previous = False
    p = header.paragraphs[0]
    p.alignment = WD_ALIGN_PARAGRAPH.RIGHT
    p.paragraph_format.first_line_indent = Cm(0)
    p.paragraph_format.space_after = Pt(0)
    if show_page_number:
        r = p.add_run()
        r.font.name = "Times New Roman"
        r.font.size = Pt(10)
        add_page_number_field(r)


def add_unnumbered_title(doc: Document, title: str) -> None:
    """Títulos pré e pós-textuais sem indicativo numérico: centralizados, caixa alta e negrito (NBR 14724)."""
    p = doc.add_paragraph()
    p.alignment = WD_ALIGN_PARAGRAPH.CENTER
    p.paragraph_format.first_line_indent = Cm(0)
    p.paragraph_format.line_spacing = 1.5
    p.paragraph_format.space_before = Pt(0)
    p.paragraph_format.space_after = Pt(18)
    p.paragraph_format.keep_with_next = True
    r = p.add_run(title.upper())
    r.font.name = "Times New Roman"
    r.font.size = Pt(12)
    r.bold = True


def add_body(
    doc: Document,
    text: str,
    indent: bool = True,
    align=WD_ALIGN_PARAGRAPH.JUSTIFY,
    bold: bool = False,
    italic: bool = False,
    size: int = 12,
    line_spacing: float = 1.5,
    space_after: int = 0,
):
    p = doc.add_paragraph()
    p.alignment = align
    p.paragraph_format.line_spacing = line_spacing
    p.paragraph_format.first_line_indent = Cm(1.25) if indent else Cm(0)
    p.paragraph_format.space_before = Pt(0)
    p.paragraph_format.space_after = Pt(space_after)
    r = p.add_run(text)
    r.font.name = "Times New Roman"
    r.font.size = Pt(size)
    r.bold = bold
    r.italic = italic
    return p


def add_bullet(doc: Document, lead: str, text: str) -> None:
    p = doc.add_paragraph(style="List Bullet")
    p.alignment = WD_ALIGN_PARAGRAPH.JUSTIFY
    p.paragraph_format.line_spacing = 1.5
    p.paragraph_format.first_line_indent = Cm(0)
    p.paragraph_format.space_before = Pt(0)
    p.paragraph_format.space_after = Pt(0)
    if lead:
        r1 = p.add_run(lead)
        r1.bold = True
        r1.font.name = "Times New Roman"
        r1.font.size = Pt(12)
    r2 = p.add_run(text)
    r2.font.name = "Times New Roman"
    r2.font.size = Pt(12)


def add_table(
    doc: Document,
    caption: str,
    headers: list[str],
    rows: list[list[str]],
    source: str = "Elaboração própria (2026).",
) -> None:
    cap = doc.add_paragraph()
    cap.alignment = WD_ALIGN_PARAGRAPH.LEFT
    cap.paragraph_format.first_line_indent = Cm(0)
    cap.paragraph_format.line_spacing = 1.0
    cap.paragraph_format.space_before = Pt(10)
    cap.paragraph_format.space_after = Pt(4)
    cap.paragraph_format.keep_with_next = True
    rc = cap.add_run(caption)
    rc.bold = True
    rc.font.name = "Times New Roman"
    rc.font.size = Pt(10)

    tbl = doc.add_table(rows=1 + len(rows), cols=len(headers))
    tbl.style = "Table Grid"
    tbl.alignment = WD_TABLE_ALIGNMENT.CENTER

    for j, h in enumerate(headers):
        cell = tbl.rows[0].cells[j]
        set_cell_shading(cell, "E2E8F0")
        set_cell_margins(cell)
        p = cell.paragraphs[0]
        p.alignment = WD_ALIGN_PARAGRAPH.LEFT
        p.paragraph_format.first_line_indent = Cm(0)
        p.paragraph_format.line_spacing = 1.0
        p.paragraph_format.space_after = Pt(0)
        r = p.add_run(h)
        r.bold = True
        r.font.name = "Times New Roman"
        r.font.size = Pt(10)

    for i, row_data in enumerate(rows):
        for j, val in enumerate(row_data):
            cell = tbl.rows[i + 1].cells[j]
            set_cell_margins(cell)
            p = cell.paragraphs[0]
            p.alignment = WD_ALIGN_PARAGRAPH.LEFT
            p.paragraph_format.first_line_indent = Cm(0)
            p.paragraph_format.line_spacing = 1.0
            p.paragraph_format.space_after = Pt(0)
            r = p.add_run(val)
            r.font.name = "Times New Roman"
            r.font.size = Pt(10)

    src = doc.add_paragraph()
    src.alignment = WD_ALIGN_PARAGRAPH.LEFT
    src.paragraph_format.first_line_indent = Cm(0)
    src.paragraph_format.line_spacing = 1.0
    src.paragraph_format.space_before = Pt(3)
    src.paragraph_format.space_after = Pt(10)
    rs = src.add_run(f"Fonte: {source}")
    rs.font.name = "Times New Roman"
    rs.font.size = Pt(10)


def add_toc_table(doc: Document, entries: list[tuple[str, str, bool, int]]) -> None:
    tbl = doc.add_table(rows=len(entries), cols=2)
    tbl.alignment = WD_TABLE_ALIGNMENT.CENTER
    remove_table_borders(tbl)

    for idx, (label, page_str, is_bold, indent_level) in enumerate(entries):
        c_left = tbl.rows[idx].cells[0]
        c_right = tbl.rows[idx].cells[1]
        c_left.width = Cm(14.2)
        c_right.width = Cm(1.8)
        set_cell_margins(c_left, top=25, bottom=25, left=0, right=60)
        set_cell_margins(c_right, top=25, bottom=25, left=60, right=0)

        p_l = c_left.paragraphs[0]
        p_l.alignment = WD_ALIGN_PARAGRAPH.LEFT
        p_l.paragraph_format.first_line_indent = Cm(0)
        p_l.paragraph_format.left_indent = Cm(indent_level * 0.6)
        p_l.paragraph_format.line_spacing = 1.15
        p_l.paragraph_format.space_after = Pt(0)
        rl = p_l.add_run(label)
        rl.font.name = "Times New Roman"
        rl.font.size = Pt(12)
        rl.bold = is_bold

        p_r = c_right.paragraphs[0]
        p_r.alignment = WD_ALIGN_PARAGRAPH.RIGHT
        p_r.paragraph_format.first_line_indent = Cm(0)
        p_r.paragraph_format.line_spacing = 1.15
        p_r.paragraph_format.space_after = Pt(0)
        rr = p_r.add_run(page_str)
        rr.font.name = "Times New Roman"
        rr.font.size = Pt(12)
        rr.bold = is_bold


def add_reference(doc: Document, prefix: str, bold_title: str, suffix: str) -> None:
    """Formata referência conforme ABNT NBR 6023:2018: alinhamento à esquerda, espaço simples, negrito no título."""
    p = doc.add_paragraph()
    p.alignment = WD_ALIGN_PARAGRAPH.LEFT
    p.paragraph_format.first_line_indent = Cm(0)
    p.paragraph_format.line_spacing = 1.0
    p.paragraph_format.space_before = Pt(0)
    p.paragraph_format.space_after = Pt(12)

    if prefix:
        r1 = p.add_run(prefix)
        r1.font.name = "Times New Roman"
        r1.font.size = Pt(12)
    if bold_title:
        r2 = p.add_run(bold_title)
        r2.font.name = "Times New Roman"
        r2.font.size = Pt(12)
        r2.bold = True
    if suffix:
        r3 = p.add_run(suffix)
        r3.font.name = "Times New Roman"
        r3.font.size = Pt(12)


TOC_STRUCTURE = [
    ("1 INTRODUÇÃO", "1 INTRODUÇÃO", True, 0),
    ("1.1 Contexto e problema", "1.1 Contexto e problema", True, 1),
    ("1.2 Cenário pedagógico visado", "1.2 Cenário pedagógico visado", True, 1),
    ("1.3 Questão orientadora", "1.3 Questão orientadora", True, 1),
    ("1.4 Objetivos", "1.4 Objetivos", True, 1),
    ("1.5 Justificativa", "1.5 Justificativa", True, 1),
    ("1.6 Organização do relatório", "1.6 Organização do relatório", True, 1),
    ("2 FUNDAMENTAÇÃO TEÓRICA E TRABALHOS CORRELATOS", "2 FUNDAMENTAÇÃO TEÓRICA E TRABALHOS CORRELATOS", True, 0),
    ("2.1 Software educativo e a relação artefato–cenário", "2.1 Software educativo e a relação artefato–cenário", True, 1),
    ("2.2 Concepção de aprendizagem adotada", "2.2 Concepção de aprendizagem adotada", True, 1),
    ("2.3 Domínio de conteúdo: a Libras como língua natural", "2.3 Domínio de conteúdo: a Libras como língua natural", True, 1),
    ("2.4 Trabalhos correlatos", "2.4 Trabalhos correlatos", True, 1),
    ("3 ANÁLISE DO CENÁRIO PEDAGÓGICO", "3 ANÁLISE DO CENÁRIO PEDAGÓGICO", True, 0),
    ("3.1 Público-alvo", "3.1 Público-alvo", True, 1),
    ("3.2 Contexto de uso", "3.2 Contexto de uso", True, 1),
    ("3.3 Objetivos de aprendizagem", "3.3 Objetivos de aprendizagem", True, 1),
    ("3.4 Atividade cognitiva pretendida", "3.4 Atividade cognitiva pretendida", True, 1),
    ("3.5 Roteiro do cenário", "3.5 Roteiro do cenário", True, 1),
    ("3.6 O preço do cenário", "3.6 O preço do cenário", True, 1),
    ("4 REQUISITOS", "4 REQUISITOS", True, 0),
    ("4.1 Requisitos pedagógicos (RP)", "4.1 Requisitos pedagógicos (RP)", True, 1),
    ("4.2 Requisitos funcionais (RF)", "4.2 Requisitos funcionais (RF)", True, 1),
    ("4.3 Requisitos não funcionais (RNF)", "4.3 Requisitos não funcionais (RNF)", True, 1),
    ("4.4 Matriz de rastreabilidade", "4.4 Matriz de rastreabilidade", True, 1),
    ("5 PROJETO E MODELAGEM", "5 PROJETO E MODELAGEM", True, 0),
    ("5.1 Processo de desenvolvimento", "5.1 Processo de desenvolvimento", True, 1),
    ("5.2 Arquitetura", "5.2 Arquitetura", True, 1),
    ("5.3 Modelagem", "5.3 Modelagem", True, 1),
    ("5.4 Design de interação e interface", "5.4 Design de interação e interface", True, 1),
    ("5.5 Design do conteúdo e das atividades", "5.5 Design do conteúdo e das atividades", True, 1),
    ("5.6 Dados de aprendizagem", "5.6 Dados de aprendizagem", True, 1),
    ("6 IMPLEMENTAÇÃO", "6 IMPLEMENTAÇÃO", True, 0),
    ("6.1 Tecnologias utilizadas", "6.1 Tecnologias utilizadas", True, 1),
    ("6.2 Funcionalidades implementadas", "6.2 Funcionalidades implementadas", True, 1),
    ("6.3 Decisões técnicas relevantes", "6.3 Decisões técnicas relevantes", True, 1),
    ("6.4 Uso de inteligência artificial", "6.4 Uso de inteligência artificial", True, 1),
    ("6.5 Testes de software", "6.5 Testes de software", True, 1),
    ("6.6 Repositório, licença e instalação", "6.6 Repositório, licença e instalação", True, 1),
    ("7 AVALIAÇÃO", "7 AVALIAÇÃO", True, 0),
    ("7.1 Desenho da avaliação", "7.1 Desenho da avaliação", True, 1),
    ("7.2 Procedimentos éticos", "7.2 Procedimentos éticos", True, 1),
    ("7.3 Resultados", "7.3 Resultados", True, 1),
    ("7.4 Divergências entre avaliadores", "7.4 Divergências entre avaliadores", True, 1),
    ("8 DISCUSSÃO E LIMITAÇÕES", "8 DISCUSSÃO E LIMITAÇÕES", True, 0),
    ("8.1 Resposta à questão orientadora", "8.1 Resposta à questão orientadora", True, 1),
    ("8.2 O que o software faz e o que ele não faz", "8.2 O que o software faz e o que ele não faz", True, 1),
    ("8.3 Limitações", "8.3 Limitações", True, 1),
    ("9 CONSIDERAÇÕES FINAIS", "9 CONSIDERAÇÕES FINAIS", True, 0),
    ("REFERÊNCIAS", "REFERÊNCIAS", True, 0),
    ("APÊNDICES", "APÊNDICES", True, 0),
    ("ANEXOS", "ANEXOS", True, 0),
]

QUADROS_STRUCTURE = [
    ("Quadro 1 – Objetivos específicos do projeto e seção correspondente", "Quadro 1 –"),
    ("Quadro 2 – Análise comparativa de trabalhos correlatos", "Quadro 2 –"),
    ("Quadro 3 – Objetivos de aprendizagem (OA) e evidências esperadas", "Quadro 3 –"),
    ("Quadro 4 – Requisitos pedagógicos do Sinaliza", "Quadro 4 –"),
    ("Quadro 5 – Requisitos funcionais priorizados (MoSCoW)", "Quadro 5 –"),
    ("Quadro 6 – Matriz de rastreabilidade entre objetivos, requisitos e avaliação", "Quadro 6 –"),
    ("Quadro 7 – Tecnologias utilizadas na implementação do Sinaliza", "Quadro 7 –"),
    ("Quadro 8 – Desenho multidimensional da avaliação do Sinaliza", "Quadro 8 –"),
    ("Quadro 9 – Lista de itens marcados com † para verificação em fonte primária", "Quadro 9 –"),
]


def build_report(output_path: str, toc_pages: dict[str, str], quadros_pages: dict[str, str]) -> None:
    doc = Document()
    configure_styles(doc)

    # -------------------------------------------------------------------------
    # SEÇÃO 0: CAPA (ABNT NBR 14724: capa não entra na contagem de páginas)
    # -------------------------------------------------------------------------
    configure_section_abnt(doc.sections[0], show_page_number=False)

    for line in [
        "UNIVERSIDADE ESTADUAL DO SUDOESTE DA BAHIA – UESB",
        "DEPARTAMENTO DE CIÊNCIAS EXATAS E TECNOLÓGICAS",
        "CURSO DE BACHARELADO EM CIÊNCIA DA COMPUTAÇÃO",
    ]:
        add_body(doc, line, indent=False, align=WD_ALIGN_PARAGRAPH.CENTER, bold=True, line_spacing=1.15)

    for _ in range(4):
        add_body(doc, "", indent=False, align=WD_ALIGN_PARAGRAPH.CENTER)

    for member in [
        "GUILHERME OLIVEIRA ARAUJO",
        "RODRIGO FERREIRA BENTO AGUIAR",
        "SIMEONE JOHNSON MACEDO BARBOSA",
    ]:
        add_body(doc, member, indent=False, align=WD_ALIGN_PARAGRAPH.CENTER, bold=True, line_spacing=1.15)

    for _ in range(3):
        add_body(doc, "", indent=False, align=WD_ALIGN_PARAGRAPH.CENTER)

    add_body(
        doc,
        "SINALIZA: PLATAFORMA VISUAL E ACESSÍVEL PARA O ENSINO ESTRUTURADO DA LÍNGUA BRASILEIRA DE SINAIS (LIBRAS)",
        indent=False,
        align=WD_ALIGN_PARAGRAPH.CENTER,
        bold=True,
        size=14,
        line_spacing=1.3,
    )

    for _ in range(6):
        add_body(doc, "", indent=False, align=WD_ALIGN_PARAGRAPH.CENTER)

    add_body(doc, "Vitória da Conquista – BA", indent=False, align=WD_ALIGN_PARAGRAPH.CENTER, bold=True, line_spacing=1.15)
    add_body(doc, "2026", indent=False, align=WD_ALIGN_PARAGRAPH.CENTER, bold=True, line_spacing=1.15)

    # -------------------------------------------------------------------------
    # SEÇÃO 1: PRÉ-TEXTUAIS (contados a partir da Folha de Rosto = pág. 1, sem exibir)
    # -------------------------------------------------------------------------
    sec_pre = doc.add_section()
    configure_section_abnt(sec_pre, show_page_number=False, start_page=1)

    for member in [
        "GUILHERME OLIVEIRA ARAUJO",
        "RODRIGO FERREIRA BENTO AGUIAR",
        "SIMEONE JOHNSON MACEDO BARBOSA",
    ]:
        add_body(doc, member, indent=False, align=WD_ALIGN_PARAGRAPH.CENTER, bold=True, line_spacing=1.15)

    for _ in range(4):
        add_body(doc, "", indent=False, align=WD_ALIGN_PARAGRAPH.CENTER)

    add_body(
        doc,
        "SINALIZA: PLATAFORMA VISUAL E ACESSÍVEL PARA O ENSINO ESTRUTURADO DA LÍNGUA BRASILEIRA DE SINAIS (LIBRAS)",
        indent=False,
        align=WD_ALIGN_PARAGRAPH.CENTER,
        bold=True,
        size=14,
        line_spacing=1.3,
    )

    for _ in range(3):
        add_body(doc, "", indent=False, align=WD_ALIGN_PARAGRAPH.CENTER)

    p_nota = doc.add_paragraph()
    p_nota.alignment = WD_ALIGN_PARAGRAPH.JUSTIFY
    p_nota.paragraph_format.left_indent = Cm(8.0)
    p_nota.paragraph_format.first_line_indent = Cm(0)
    p_nota.paragraph_format.line_spacing = 1.0
    p_nota.paragraph_format.space_after = Pt(0)
    r_nota = p_nota.add_run(
        "Relatório final de desenvolvimento apresentado à disciplina Software Educativo do Curso de Ciência da Computação da Universidade Estadual do Sudoeste da Bahia, como requisito parcial de avaliação. Professor: Prof. Gidevaldo Novais dos Santos."
    )
    r_nota.font.name = "Times New Roman"
    r_nota.font.size = Pt(10)

    for _ in range(5):
        add_body(doc, "", indent=False, align=WD_ALIGN_PARAGRAPH.CENTER)
    add_body(doc, "Vitória da Conquista – BA", indent=False, align=WD_ALIGN_PARAGRAPH.CENTER, bold=True, line_spacing=1.15)
    add_body(doc, "2026", indent=False, align=WD_ALIGN_PARAGRAPH.CENTER, bold=True, line_spacing=1.15)
    doc.add_page_break()

    # RESUMO E ABSTRACT (NBR 6028:2021)
    add_unnumbered_title(doc, "RESUMO")
    add_body(
        doc,
        "Aprendizes iniciantes da Língua Brasileira de Sinais (Libras) enfrentam obstáculos significativos quando estudam por materiais estáticos que ocultam o movimento e as expressões faciais gramaticais, ou por aplicativos que reduzem a língua a traduções literais do português e a competições punitivas. Este projeto visa ao cenário pedagógico de estudo autônomo e mediado por instrutores, no qual estudantes observam demonstrações audiovisuais completas, discriminam parâmetros fonológicos, realizam exercícios com feedback explicativo e consolidam o vocabulário por revisão espaçada. O software Sinaliza oferece catálogo de cursos, trilha progressiva, reprodutor visual com controle de velocidade e repetição, sete modelos de atividades, dicionário visual, agendamento transparente de revisões e ambiente de autoria com validação linguística obrigatória antes da publicação, construído sobre arquitetura web separada entre interface acessível e servidor de regras pedagógicas e persistência relacional. O sistema foi avaliado quanto à integridade técnica, segurança, acessibilidade sem mouse, adequação pedagógica e desempenho sob concorrência em cenários simulados de estudante e instrutor. Os resultados confirmaram estabilidade funcional, isolamento de permissões e proteção contra manipulação de respostas, destacando-se como principal limitação a ausência de estudo empírico com estudantes em sala real e a necessidade de gravação definitiva do acervo audiovisual com sinalizadores surdos fluentes.",
        indent=False,
        line_spacing=1.5,
        space_after=12,
    )
    p_kw = doc.add_paragraph()
    p_kw.alignment = WD_ALIGN_PARAGRAPH.LEFT
    p_kw.paragraph_format.first_line_indent = Cm(0)
    p_kw.paragraph_format.line_spacing = 1.5
    p_kw.paragraph_format.space_after = Pt(18)
    r_kw1 = p_kw.add_run("Palavras-chave: ")
    r_kw1.font.name = "Times New Roman"
    r_kw1.font.size = Pt(12)
    r_kw1.bold = True
    r_kw2 = p_kw.add_run("Software educativo. Libras. Acessibilidade. Metodologias de ensino. Repetição espaçada.")
    r_kw2.font.name = "Times New Roman"
    r_kw2.font.size = Pt(12)

    add_unnumbered_title(doc, "ABSTRACT")
    add_body(
        doc,
        "Beginner learners of Brazilian Sign Language (Libras) face significant obstacles when studying through static materials that obscure movement and grammatical facial expressions, or through applications that reduce the language to literal word-by-word Portuguese translation and punitive competition. This project targets an autonomous and instructor-mediated pedagogical scenario in which students observe complete audiovisual demonstrations, discriminate phonological parameters, complete exercises with explanatory feedback, and consolidate vocabulary through spaced repetition. The Sinaliza software provides a course catalog, progressive learning path, visual player with speed and loop controls, seven activity models, a visual dictionary, transparent review scheduling, and an authoring environment with mandatory linguistic validation prior to publication, built on an architecture that separates the accessible interface from pedagogical rules and relational persistence. The system was evaluated for technical integrity, security, mouseless accessibility, pedagogical adequacy, and performance under concurrency across simulated student and instructor journeys. Results confirmed functional stability, permission isolation, and protection against answer tampering, while the main limitations are the absence of empirical classroom studies with learners and the pending recording of definitive video content with fluent deaf signers.",
        indent=False,
        line_spacing=1.5,
        space_after=12,
    )
    p_akw = doc.add_paragraph()
    p_akw.alignment = WD_ALIGN_PARAGRAPH.LEFT
    p_akw.paragraph_format.first_line_indent = Cm(0)
    p_akw.paragraph_format.line_spacing = 1.5
    r_akw1 = p_akw.add_run("Keywords: ")
    r_akw1.font.name = "Times New Roman"
    r_akw1.font.size = Pt(12)
    r_akw1.bold = True
    r_akw2 = p_akw.add_run("Educational software. Libras. Accessibility. Teaching methodologies. Spaced repetition.")
    r_akw2.font.name = "Times New Roman"
    r_akw2.font.size = Pt(12)
    doc.add_page_break()

    # LISTA DE QUADROS
    add_unnumbered_title(doc, "LISTA DE QUADROS")
    quadros_entries = [
        (label, quadros_pages.get(prefix, "—"), False, 0)
        for label, prefix in QUADROS_STRUCTURE
    ]
    add_toc_table(doc, quadros_entries)
    doc.add_page_break()

    # LISTA DE ABREVIATURAS E SIGLAS
    add_unnumbered_title(doc, "LISTA DE ABREVIATURAS E SIGLAS")
    siglas = [
        ("ABNT", "Associação Brasileira de Normas Técnicas"),
        ("CM", "Configuração de Mão"),
        ("ENM", "Expressões Não Manuais"),
        ("LBI", "Lei Brasileira de Inclusão (Lei nº 13.146/2015)"),
        ("LGPD", "Lei Geral de Proteção de Dados Pessoais (Lei nº 13.709/2018)"),
        ("Libras", "Língua Brasileira de Sinais"),
        ("M", "Movimento"),
        ("O", "Orientação da Palma"),
        ("OA", "Objetivo de Aprendizagem"),
        ("PA", "Ponto de Articulação"),
        ("RBAC", "Controle de Acesso Baseado em Papéis"),
        ("RF / RNF / RP", "Requisito Funcional / Requisito Não Funcional / Requisito Pedagógico"),
        ("SM-2", "Algoritmo de Repetição Espaçada SuperMemo 2"),
        ("SRS", "Sistema de Revisão Espaçada"),
        ("UESB", "Universidade Estadual do Sudoeste da Bahia"),
        ("WCAG", "Web Content Accessibility Guidelines"),
    ]
    for sig, desc in siglas:
        add_body(doc, f"{sig} – {desc}", indent=False, align=WD_ALIGN_PARAGRAPH.LEFT, line_spacing=1.15)
    doc.add_page_break()

    # SUMÁRIO (NBR 6027:2012)
    add_unnumbered_title(doc, "SUMÁRIO")
    toc_entries = [
        (display, toc_pages.get(marker, "—"), is_bold, indent_lvl)
        for display, marker, is_bold, indent_lvl in TOC_STRUCTURE
    ]
    add_toc_table(doc, toc_entries)

    # -------------------------------------------------------------------------
    # SEÇÃO 2: ELEMENTOS TEXTUAIS E PÓS-TEXTUAIS (exibe numeração ABNT no canto superior direito)
    # -------------------------------------------------------------------------
    sec_text = doc.add_section()
    configure_section_abnt(sec_text, show_page_number=True)

    # 1 INTRODUÇÃO
    doc.add_heading("1 INTRODUÇÃO", level=1)

    doc.add_heading("1.1 Contexto e problema", level=2)
    add_body(
        doc,
        "A comunicação efetiva entre pessoas surdas e ouvintes no Brasil ainda esbarra na carência de espaços de aprendizagem acessíveis e linguisticamente consistentes da Língua Brasileira de Sinais (Libras). Embora reconhecida pela Lei Federal nº 10.436/2002 e regulamentada pelo Decreto nº 5.626/2005 como língua natural dotada de estrutura gramatical própria, a Libras continua sendo frequentemente compreendida pelo senso comum como um conjunto de gestos intuitivos ou como mera representação manual do português (BRASIL, 2002, 2005).",
    )
    add_body(
        doc,
        "Quando estudantes iniciantes tentam aprender Libras fora da sala de aula presencial, deparam-se com três obstáculos concretos. O primeiro é a natureza tridimensional e simultânea da língua: ilustrações estáticas em apostilas não conseguem demonstrar com precisão a trajetória do movimento, a velocidade de execução nem as expressões faciais e corporais que distinguem uma afirmação de uma pergunta ou negação (QUADROS; KARNOPP, 2004). O segundo obstáculo é a fragmentação pedagógica: vídeos soltos em redes sociais ensinam sinais isolados sem progressão curricular, sem verificação de compreensão e sem revisão ao longo do tempo. O terceiro obstáculo está em aplicativos populares que copiam modelos de gamificação competitiva com vidas limitantes, moedas e rankings, punindo o erro do aprendiz em vez de explicar a diferença visual e linguística que causou a confusão.",
    )
    add_body(
        doc,
        "Esse problema foi escolhido pela equipe por unir relevância social direta no contexto universitário — onde licenciandos e futuros profissionais precisam desenvolver letramento básico e respeitoso em Libras — à oportunidade de projetar um software educativo em que cada decisão técnica responde a uma necessidade real de ensino, e não a modismos de entretenimento.",
    )

    doc.add_heading("1.2 Cenário pedagógico visado", level=2)
    add_body(
        doc,
        "O cenário pedagógico visado pelo Sinaliza compreende estudantes iniciantes sem conhecimento prévio de Libras (nível A1) que realizam sessões individuais de estudo de quatro a seis minutos em ambiente domiciliar ou acadêmico, observando demonstrações audiovisuais com enquadramento completo do sinalizador e controle de velocidade, resolvendo atividades de percepção visual, parâmetros fonológicos e ordenação sintática com retorno explicativo imediato sem punição de vidas, consultando um dicionário visual organizado e consolidando o vocabulário em revisões espaçadas, a partir de um currículo previamente curado e validado linguisticamente por instrutores e educadores de Libras.",
    )

    doc.add_heading("1.3 Questão orientadora", level=2)
    add_body(
        doc,
        "Em que medida um software educativo visual e acessível, livre de dependência sonora e de gamificação punitiva, estruturado sobre os cinco parâmetros fonológicos da Libras e apoiado por feedback explicativo, revisão espaçada transparente e fluxo de validação linguística, pode sustentar a aprendizagem progressiva e autônoma de fundamentos da Libras no cenário de estudo extraclasse?",
    )

    doc.add_heading("1.4 Objetivos", level=2)
    add_body(
        doc,
        "Objetivo geral (OG): Conceber, implementar e avaliar o software educativo Sinaliza para viabilizar a aprendizagem visual, progressiva e linguisticamente fundamentada da Libras em cenário autônomo apoiado por curadoria docente.",
        indent=False,
        space_after=6,
    )
    add_table(
        doc,
        "Quadro 1 – Objetivos específicos do projeto e seção correspondente",
        ["Código", "Objetivo específico", "Seção na qual é atendido"],
        [
            ["OE1", "Caracterizar o cenário pedagógico, os obstáculos de aprendizagem e os requisitos do sistema", "3 e 4"],
            ["OE2", "Projetar a arquitetura pedagógica, o fluxo de validação e a interação visual acessível", "5"],
            ["OE3", "Implementar um protótipo funcional completo sem dados simulados", "6"],
            ["OE4", "Avaliar o software quanto à qualidade técnica, acessibilidade e adequação ao cenário pedagógico", "7"],
        ],
    )

    doc.add_heading("1.5 Justificativa", level=2)
    add_body(
        doc,
        "Materiais impressos não capturam a dinâmica espaço-visual dos sinais, e aulas presenciais isoladas oferecem pouco tempo para prática individual repetitiva no ritmo de cada estudante. Um software educativo dedicado permite que o aprendiz pause, reduza a velocidade da sinalização para observar detalhes da mão e da face, receba explicações imediatas sobre por que duas configurações se confundem e retome o conteúdo exato no intervalo ótimo de memória. Ao mesmo tempo, o sistema protege a legitimidade da língua ao impedir que conteúdos sejam publicados sem validação especializada.",
    )

    doc.add_heading("1.6 Organização do relatório", level=2)
    add_body(
        doc,
        "A Seção 2 apresenta a fundamentação teórica sobre software educativo, metodologias de ensino, linguística da Libras e trabalhos correlatos. A Seção 3 analisa o cenário pedagógico e os custos para que ele funcione. A Seção 4 estabelece os requisitos pedagógicos, funcionais, não funcionais e a matriz de rastreabilidade. A Seção 5 detalha o projeto, a modelagem e o design da aprendizagem. A Seção 6 descreve a implementação e os testes realizados. A Seção 7 apresenta o desenho e os resultados da avaliação. A Seção 8 discute as respostas e limitações do produto, e a Seção 9 traz as considerações finais.",
    )

    # 2 FUNDAMENTAÇÃO TEÓRICA E TRABALHOS CORRELATOS
    doc.add_heading("2 FUNDAMENTAÇÃO TEÓRICA E TRABALHOS CORRELATOS", level=1)

    doc.add_heading("2.1 Software educativo e a relação artefato–cenário", level=2)
    add_body(
        doc,
        "Conforme Tchounikine (2011), um software não possui valor educativo intrínseco apenas por exibir conteúdos escolares ou recursos multimídia; ele se torna educativo na relação que estabelece com um cenário pedagógico definido, envolvendo objetivos claros, atividades cognitivas coerentes e papel definido para estudantes e docentes. Essa perspectiva guiou o enxugamento rigoroso do Sinaliza: durante a concepção, optou-se por remover elementos decorativos ou competitivos (vidas limitantes, moedas, loja de itens, rankings e mascote) porque desviavam a atenção do aprendiz e não sustentavam nenhum objetivo real de aquisição linguística.",
    )
    add_body(
        doc,
        "Na classificação discutida por Valente (1999) †, o Sinaliza situa-se na interseção entre tutorial estruturado e ambiente de exercício e prática com feedback formativo. Valente (1999) † adverte que softwares de exercício e prática frequentemente falham quando apenas informam certo ou errado, induzindo tentativa e erro mecânica. Para superar essa limitação, o Sinaliza adota retorno explicativo obrigatório em todas as alternativas — esclarecendo o traço visual ou gramatical envolvido — e substitui a punição de erros pelo reenfileiramento reflexivo na mesma sessão e na revisão espaçada.",
    )

    doc.add_heading("2.2 Concepção de aprendizagem adotada", level=2)
    add_body(
        doc,
        "Como o usuário aprende no Sinaliza? O percurso combina três metodologias de ensino complementares: (1) microaprendizagem visual-first com controle de carga cognitiva, em que cada lição dura poucos minutos, elimina distrações laterais e entrega ao estudante o controle do ritmo do vídeo (pausa, repetição contínua e redução para metade ou três quartos da velocidade natural); (2) aprendizagem ativa por discriminação e contraste, na qual o estudante não apenas memoriza traduções isoladas, mas compara pares mínimos de sinais, identifica expressões não manuais e organiza blocos conceituais conforme a sintaxe da Libras; e (3) consolidação por repetição espaçada transparente, na qual os sinais em que o aprendiz demonstrou dificuldade retornam com maior prioridade e frequência do que aqueles já fixados.",
    )

    doc.add_heading("2.3 Domínio de conteúdo: a Libras como língua natural", level=2)
    add_body(
        doc,
        "A Libras organiza-se sobre cinco parâmetros fonológicos simultâneos: Configuração de Mão (CM), Ponto de Articulação ou Locação (PA), Movimento (M), Orientação da Palma (O) e Expressões Não Manuais (ENM) (FERREIRA BRITO, 1995 †; QUADROS; KARNOPP, 2004). Alterar apenas um desses parâmetros pode transformar completamente o significado do sinal. Além disso, sua gramática dispensa artigos definidos e indefinidos do português, utiliza o espaço neutro para estabelecer referentes e emprega frequentemente a ordem sintática Tópico-Comentário (FELIPE, 2007 †).",
    )
    add_body(
        doc,
        "Entre as concepções alternativas mais comuns de aprendizes ouvintes estão: acreditar que soletrar palavras no alfabeto manual (datilologia) equivale a falar em Libras — quando, na verdade, a datilologia restringe-se a nomes próprios, siglas e termos sem sinal estabelecido — e ignorar os movimentos de sobrancelhas, cabeça e tronco que marcam perguntas e negações. O currículo do Sinaliza enfrenta essas dificuldades diretamente desde as primeiras unidades.",
    )

    doc.add_heading("2.4 Trabalhos correlatos", level=2)
    add_body(
        doc,
        "Foram consultados os anais e periódicos nacionais da área de Informática na Educação (RBIE, CBIE e RENOTE) e o portal SciELO, empregando a string de busca (\"software educativo\" OR \"aplicativo\" OR \"dicionário\") AND \"Libras\" AND (\"ensino\" OR \"aprendizagem\" OR \"acessibilidade\"). O Quadro 2 sintetiza quatro soluções representativas analisadas.",
    )
    add_table(
        doc,
        "Quadro 2 – Análise comparativa de trabalhos correlatos",
        ["Trabalho", "Público e conteúdo", "Cenário pedagógico", "Tipo de avaliação", "Lacuna que este projeto ocupa"],
        [
            [
                "Suíte VLibras (UFPB / Governo Federal) †",
                "Pessoas surdas e ouvintes; tradução automática Português–Libras",
                "Ferramenta assistiva de tradução de textos digitais via avatar 3D",
                "Estudos de acessibilidade e limites de tradução automática na literatura †",
                "Não oferece trilha curricular progressiva, exercícios fonológicos nem revisão espaçada",
            ],
            [
                "Hand Talk (aplicativo comercial) †",
                "Público geral; tradução pontual e vocabulário introdutório",
                "Tradutor por avatar 3D com seção de vocabulário",
                "Avaliações de usabilidade e acessibilidade publicadas em eventos da SBC †",
                "Baseado em avatar sintético e tradução pontual; não prioriza vídeo humano completo nem validação curricular aberta",
            ],
            [
                "ProDeaf †",
                "Ouvintes e surdos; conversão de voz e texto para sinais",
                "Apoio rápido à comunicação cotidiana via tradutor móvel",
                "Relatos técnicos e avaliações preliminares †",
                "Foco comunicacional imediato, sem percurso didático, feedback explicativo nem SRS",
            ],
            [
                "Dicionário Capovilla / Sinalários Digitais †",
                "Estudantes, docentes e intérpretes; léxico de Libras",
                "Consulta dicionarizada de referência lexical",
                "Validação lexicográfica e uso acadêmico †",
                "Consulta passiva sem atividades interativas, acompanhamento de domínio ou revisão programada",
            ],
        ],
        source="Elaboração própria a partir de consulta à literatura (2026).",
    )
    add_body(
        doc,
        "O diferencial do Sinaliza frente aos correlatos está na articulação de cenário: em vez de oferecer um tradutor automático ou um repositório passivo de vídeos, integra ensino progressivo centrado nos cinco parâmetros da Libras, exercícios com feedback explicativo, dicionário visual e revisão espaçada sob governança formal de validação linguística.",
    )

    # 3 ANÁLISE DO CENÁRIO PEDAGÓGICO
    doc.add_heading("3 ANÁLISE DO CENÁRIO PEDAGÓGICO", level=1)

    doc.add_heading("3.1 Público-alvo", level=2)
    add_body(
        doc,
        "O público-alvo primário é formado por jovens adultos e adultos ouvintes (como estudantes universitários de graduação e licenciaturas) sem conhecimento prévio de Libras, habituados ao uso básico de navegadores em computador ou celular. O público secundário reúne instrutores e docentes de Libras — com participação fundamental de pessoas surdas fluentes — que atuam na criação, organização, revisão e validação dos sinais e atividades. A caracterização baseou-se no contexto acadêmico da UESB e nas diretrizes de acessibilidade da Lei Brasileira de Inclusão, exigindo independência completa de áudio e compatibilidade com telas pequenas.",
    )

    doc.add_heading("3.2 Contexto de uso", level=2)
    add_body(
        doc,
        "A plataforma destina-se ao estudo individual a distância ou híbrido, em sessões curtas fora do horário de aula ou como material complementar de disciplinas introdutórias. Antes do uso pelos estudantes, o instrutor organiza o curso e submete os sinais à validação. Durante o estudo, o aluno conduz seu ritmo, podendo pausar, repetir e rever lições já concluídas. Após cada sessão, o sistema consolida os registros de acerto e dificuldade para orientar a revisão futura.",
    )

    doc.add_heading("3.3 Objetivos de aprendizagem", level=2)
    add_table(
        doc,
        "Quadro 3 – Objetivos de aprendizagem (OA) e evidências esperadas",
        ["Código", "Ao final, o estudante será capaz de...", "Evidência de que foi atingido [ESPERADO]"],
        [
            [
                "OA1",
                "Identificar as configurações de mão do alfabeto manual e distinguir quando empregar a datilologia em nomes próprios e siglas.",
                "Aproveitamento >= 80% nas atividades da Unidade 1 registrado no histórico de progresso.",
            ],
            [
                "OA2",
                "Reconhecer sinais cotidianos de saudação, cortesia e apresentação pessoal em vídeo sob velocidade natural e reduzida.",
                "Acertos consistentes nas atividades de reconhecimento e promoção dos sinais ao nível dominado na revisão espaçada.",
            ],
            [
                "OA3",
                "Discriminar alterações nos cinco parâmetros fonológicos (CM, PA, M, O e ENM) como elementos que modificam o significado do sinal.",
                "Resolução correta de exercícios de identificação de parâmetros e expressões não manuais.",
            ],
            [
                "OA4",
                "Organizar conceitos em sequência compatível com a sintaxe da Libras sem transpor artigos ou estruturas literais do português.",
                "Submissão válida nos exercícios de ordenação sintática avaliada no servidor.",
            ],
        ],
    )

    doc.add_heading("3.4 Atividade cognitiva pretendida", level=2)
    add_body(
        doc,
        "A atividade cognitiva pretendida vai além da memorização mecânica de pares palavra-gesto. Espera-se que o estudante desenvolva atenção visual analítica (observando simultaneamente mãos, posição corporal e expressão facial), realize comparações entre sinais visualmente próximos, interprete intenções comunicativas em contexto e monitore suas próprias dificuldades ao revisitar sinais priorizados pelo sistema de revisão.",
    )

    doc.add_heading("3.5 Roteiro do cenário", level=2)
    roteiro = [
        "Passo 1: O instrutor organiza um curso, cadastra unidades, lições, sinais com seus cinco parâmetros e exercícios com explicações pedagógicas, submetendo o material à validação linguística e publicação.",
        "Passo 2: O estudante acessa o catálogo público, conhece os objetivos e o nível do curso, cria sua conta e realiza matrícula.",
        "Passo 3: Na trilha de aprendizagem, o estudante visualiza lições concluídas, disponíveis e bloqueadas, bem como o atalho direto para continuar de onde parou.",
        "Passo 4: Ao abrir uma lição, lê a introdução contextual, assiste ao vídeo demonstrativo (podendo reduzir a velocidade para 0,5x ou 0,75x e ativar repetição contínua) e responde por clique, toque ou teclado.",
        "Passo 5: O sistema valida a resposta imediatamente e exibe um retorno explicativo; se houver erro, a questão retorna ao final da mesma lição sem perda de vidas e o sinal é marcado como prioridade para revisão espaçada.",
        "Passo 6: Caso o estudante precise interromper o estudo no meio de uma lição, ao retornar posteriormente retoma exatamente das atividades ainda não respondidas corretamente.",
        "Passo 7: Ao atingir o domínio mínimo (80%), a lição é concluída, a etapa seguinte é desbloqueada, o painel de progresso reflete o avanço real e o estudante passa a consultar e revisar o vocabulário no dicionário e na área de revisão.",
    ]
    for passo in roteiro:
        add_body(doc, passo, indent=False, line_spacing=1.5)

    doc.add_heading("3.6 O preço do cenário", level=2)
    add_body(
        doc,
        "O software reduz drasticamente o esforço docente de acompanhar individualmente o ritmo de memorização de dezenas de estudantes e oferece prática ilimitada sem constrangimento diante do erro. Contudo, esse cenário cria custos humanos e institucionais que precisam ser planejados: demanda tempo de gravação em estúdio simples com fundo neutro e sinalizadores surdos fluentes, horas de revisão por especialistas em Libras antes da publicação, gestão documental de cessão de uso de imagem e manutenção contínua da infraestrutura de hospedagem.",
    )

    # 4 REQUISITOS
    doc.add_heading("4 REQUISITOS", level=1)

    doc.add_heading("4.1 Requisitos pedagógicos (RP)", level=2)
    add_table(
        doc,
        "Quadro 4 – Requisitos pedagógicos do Sinaliza",
        ["Código", "Requisito pedagógico", "Origem (OA, teoria ou público)"],
        [
            ["RP1", "Todo exercício deve fornecer feedback explicativo sobre a natureza visual ou gramatical do acerto e do erro, sem punição de vidas.", "OA2, OA3; Seção 2.2"],
            ["RP2", "Nenhuma questão de reconhecimento deve exibir a glosa ou pista da resposta no enunciado antes da tentativa do estudante.", "OA1, OA2; Rigor avaliativo"],
            ["RP3", "Os vídeos demonstrativos devem oferecer repetição contínua e velocidades reduzidas (0,5x e 0,75x) sem depender de áudio.", "OA2, OA3; Carga cognitiva e acessibilidade"],
            ["RP4", "Sinais em que o estudante errou devem ser priorizados automaticamente em sessões transparentes de revisão espaçada.", "OA2; Retenção de longo prazo"],
            ["RP5", "Conteúdos em rascunho ou sem validação linguística formal nunca podem ser publicados aos estudantes.", "Seção 2.3; Legitimidade da Libras"],
        ],
    )

    doc.add_heading("4.2 Requisitos funcionais (RF)", level=2)
    add_table(
        doc,
        "Quadro 5 – Requisitos funcionais priorizados (MoSCoW)",
        ["Código", "Requisito funcional", "Prioridade", "Atende a"],
        [
            ["RF1", "O sistema deve gerenciar cadastro, autenticação, papéis (estudante, instrutor, administrador) e preferências de acessibilidade.", "Must", "RP3, RNF"],
            ["RF2", "O sistema deve apresentar catálogo multi-curso e permitir matrícula com desbloqueio inicial da primeira lição.", "Must", "RP5"],
            ["RF3", "O sistema deve exibir trilha progressiva com estados claros e retomada do ponto exato onde o estudante parou.", "Must", "RP1, RP4"],
            ["RF4", "O sistema deve oferecer reprodutor de vídeo visual-first com pausa, loop, controle de velocidade, tela cheia e atalhos de teclado.", "Must", "RP3"],
            ["RF5", "O sistema deve suportar sete modelos de exercício com validação no servidor e ocultação prévia das respostas corretas.", "Must", "RP1, RP2"],
            ["RF6", "O sistema deve disponibilizar dicionário visual pesquisável por significado, categoria e parâmetros fonológicos.", "Must", "RP3, RP5"],
            ["RF7", "O sistema deve calcular revisões espaçadas pelo algoritmo SM-2, ordenando por menor fator de facilidade.", "Must", "RP4"],
            ["RF8", "O sistema deve exibir progresso real com base em lições concluídas, domínio por unidade, precisão recente e histórico.", "Must", "RP1, RP4"],
            ["RF9", "O sistema deve oferecer gestão de conteúdo com fluxo editorial (rascunho -> em_revisao -> validado -> publicado -> arquivado) e histórico.", "Should", "RP5"],
            ["RF10", "Reconhecimento automático de sinais pela câmera do dispositivo.", "Won't (MVP)", "Adiado por baixa precisão em ENM e privacidade"],
        ],
    )

    doc.add_heading("4.3 Requisitos não funcionais (RNF)", level=2)
    add_body(
        doc,
        "Seguindo a norma ISO/IEC 25010, as diretrizes WCAG 2.2 Nível AA, a Lei Brasileira de Inclusão e a LGPD, o sistema atende aos seguintes requisitos não funcionais: (a) Usabilidade e Acessibilidade: operação integral sem áudio, navegação completa por teclado, foco visível, link de salto para conteúdo principal, suporte a alto contraste e respeito à preferência de movimento reduzido; (b) Desempenho: tempo de resposta rápido nas consultas de catálogo e lições e vídeos leves adequados a conexões móveis; (c) Segurança e Privacidade: verificação rigorosa de sessão e permissões no servidor, isolamento estrito de dados entre estudantes, controle de taxa contra abuso, minimização de dados pessoais e proteção quanto à eventual admissão de menores (Art. 14 da LGPD); (d) Manutenibilidade e Portabilidade: separação clara entre interface e regras de negócio, com implantação reproduzível em ambientes isolados.",
    )

    doc.add_heading("4.4 Matriz de rastreabilidade", level=2)
    add_table(
        doc,
        "Quadro 6 – Matriz de rastreabilidade entre objetivos, requisitos e avaliação",
        ["Objetivo de aprendizagem", "Requisito pedagógico", "Requisitos funcionais", "Componente ou tela", "Critério de avaliação (Seção 7)"],
        [
            ["OA1", "RP1, RP2, RP3", "RF2, RF3, RF4, RF5", "Catálogo, Trilha e Player de Lição", "Jornada 1 (conclusão com >= 80% e zero vazamento de resposta)"],
            ["OA2", "RP1, RP3, RP4", "RF4, RF5, RF6, RF7, RF8", "Reprodutor de Vídeo, Dicionário, Revisão e Progresso", "Persistência de retomada, busca no dicionário e agendamento SM-2"],
            ["OA3", "RP1, RP2, RP3", "RF4, RF5, RF6", "Atividades de Parâmetros e ENM; Ficha do Dicionário", "Exibição dos 5 parâmetros e acessibilidade sem mouse/áudio"],
            ["OA4", "RP1, RP2", "RF5, RF8", "Atividade de Ordenação Sintática", "Validação de ordens gramaticais aceitas no servidor"],
            ["Governança (transversal)", "RP5", "RF1, RF9", "Perfil, Gestão de Conteúdo e Controle de Acesso", "Jornadas 3 e 4 (isolamento entre instrutores e fluxo editorial)"],
        ],
    )
    add_body(
        doc,
        "Todos os objetivos de aprendizagem possuem requisitos pedagógicos, funcionais e critérios de avaliação vinculados. O requisito RF10 (câmera) e mecânicas competitivas foram cortados por não contribuírem com segurança e confiabilidade para o cenário definido.",
    )

    # 5 PROJETO E MODELAGEM
    doc.add_heading("5 PROJETO E MODELAGEM", level=1)

    doc.add_heading("5.1 Processo de desenvolvimento", level=2)
    add_body(
        doc,
        "O processo adotado foi a prototipação evolutiva incremental em dez etapas ordenadas: auditoria do protótipo inicial, enxugamento de escopo, registro das decisões arquiteturais, modelagem curricular e metodológica, implementação do servidor de negócio e banco relacional, integração da interface web, auditoria multidimensional de qualidade e homologação por jornadas de estudante, instrutor e segurança.",
    )

    doc.add_heading("5.2 Arquitetura", level=2)
    add_body(
        doc,
        "A arquitetura separa a aplicação em camadas independentes: a interface web cuida exclusivamente da apresentação acessível e interação do usuário; o serviço de identidade autentica credenciais; o servidor de negócio concentra todas as regras pedagógicas, cálculo de domínio, agendamento de revisões e autorização de acesso; o banco relacional garante integridade transacional; e o armazenamento de objetos entrega os vídeos demonstrativos. Essa decisão impede que o navegador consulte respostas corretas antecipadamente ou altere o próprio progresso.",
    )

    doc.add_heading("5.3 Modelagem", level=2)
    add_body(
        doc,
        "A modelagem de casos de uso contempla três perfis: o Estudante (exploração de cursos, matrícula, estudo na trilha, resolução de atividades, consulta ao dicionário, revisão espaçada, acompanhamento de domínio e preferências de acessibilidade), o Instrutor (criação de cursos autorizados, unidades, lições, sinais, mídias licenciadas, exercícios e envio para validação) e o Administrador (gestão de contas e permissões, aprovação da validação linguística e auditoria editorial).",
    )
    add_body(
        doc,
        "No modelo de dados relacional (19 tabelas), o núcleo multi-curso separa cursos, unidades, lições e vocabulário geral de uma tabela de extensão dedicada aos cinco parâmetros fonológicos da Libras. Dessa forma, o motor de progresso e revisão espaçada permanece reutilizável para outros cursos sem perder a riqueza linguística exigida pela Libras. As tabelas de progresso registram cada tentativa individual, a última resposta correta por exercício (viabilizando retomar lições interrompidas) e os parâmetros individuais do algoritmo SM-2.",
    )
    add_body(
        doc,
        "A máquina de estados do conteúdo impõe a sequência rascunho -> em_revisao -> validado -> publicado -> arquivado, mantendo trilha imutável de quem submeteu, validou e publicou cada item.",
    )

    doc.add_heading("5.4 Design de interação e interface", level=2)
    add_body(
        doc,
        "A navegação foi simplificada para cinco áreas principais (Aprender, Dicionário, Revisão, Progresso e Perfil), eliminando menus redundantes e elementos puramente decorativos. Toda a iconografia utiliza símbolos vetoriais consistentes sem emojis. Na tela de lição, a barra lateral é removida para manter o foco total no vídeo demonstrativo, oferecendo atalhos de teclado (teclas 1 a 4 para alternativas, Barra de Espaço para pausar ou retomar o vídeo, Enter para confirmar e Esc para sair) e alertas visuais claros que não dependem de som.",
    )

    doc.add_heading("5.5 Design do conteúdo e das atividades", level=2)
    add_body(
        doc,
        "O primeiro curso estruturado (Libras: Fundamentos de Comunicação — Nível A1) organiza-se em cinco unidades progressivas: (1) percepção visual, cultura surda e datilologia; (2) cumprimentos, cortesia, sinal pessoal e os cinco parâmetros; (3) numerais e linha do tempo espacial; (4) pessoas, espaço neutro e sentenças curtas; e (5) microdiálogos e variações regionais. Sete tipos de exercício cobrem reconhecimento em vídeo, associação visual, identificação de parâmetros, compreensão de situações comunicativas, interpretação de expressões não manuais, sinal em contexto e ordenação sintática em Libras.",
    )

    doc.add_heading("5.6 Dados de aprendizagem", level=2)
    add_body(
        doc,
        "São armazenados apenas os dados indispensáveis ao acompanhamento pedagógico: histórico de tentativas, estado de conclusão das lições, domínio por unidade, intervalos de revisão espaçada e dias ativos de estudo. Cada estudante acessa exclusivamente os próprios registros, em conformidade com o princípio de minimização e privacidade da LGPD.",
    )

    # 6 IMPLEMENTAÇÃO
    doc.add_heading("6 IMPLEMENTAÇÃO", level=1)

    doc.add_heading("6.1 Tecnologias utilizadas", level=2)
    add_table(
        doc,
        "Quadro 7 – Tecnologias utilizadas na implementação do Sinaliza",
        ["Camada", "Tecnologia e versão", "Justificativa da escolha"],
        [
            ["Interface", "Next.js 15.5, React 19, TypeScript 5.7, Tailwind CSS 3.4, shadcn/ui", "Preservação do frontend existente com tipagem estrita, acessibilidade e execução standalone."],
            ["Lógica / servidor", "Go 1.27, net/http, chi/v5, golang-jwt/v5, log/slog", "Serviço independente, leve, seguro em concorrência e com separação clara entre handlers, serviços e repositórios."],
            ["Persistência", "PostgreSQL 16, pgx/v5, 4 migrations SQL versionadas", "Integridade referencial forte, transações atômicas e consultas parametrizadas."],
            ["Integração e identidade", "REST API /api/v1 (OpenAPI 3.1, RFC 7807) e Supabase Auth (JWKS)", "Contrato explícito ponta a ponta e reutilização segura do fluxo de identidade."],
            ["Distribuição e CI", "Docker multi-stage, Docker Compose, GitHub Actions, MinIO/S3", "Reprodutibilidade entre desenvolvimento, testes, homologação e produção."],
        ],
    )

    doc.add_heading("6.2 Funcionalidades implementadas", level=2)
    add_body(
        doc,
        "Os requisitos essenciais RF1 a RF8 foram implementados de ponta a ponta com persistência real no banco de dados. O estudante navega pelo catálogo multi-curso, realiza matrícula, acompanha sua trilha com atalho de retomada, executa lições no reprodutor visual de vídeo com controle de velocidade e tela cheia, resolve os sete modelos de exercício com feedback explicativo, consulta o dicionário visual filtrando por parâmetros da Libras, realiza sessões de revisão espaçada e acompanha o domínio real alcançado. O requisito RF9 encontra-se completo no servidor e implementado na interface administrativa para criação de cursos, fluxo editorial completo e consulta ao histórico, ficando os formulários web dedicados para cadastro de unidades e exercícios diretamente pela tela de gestão planejados como extensão futura.",
    )

    doc.add_heading("6.3 Decisões técnicas relevantes", level=2)
    add_bullet(doc, "1. Substituição de exportação estática por servidor dinâmico: ", "permitiu proteção real de rotas privadas, cabeçalhos de segurança e carregamento dinâmico de cursos e lições do banco sem recompilar a aplicação.")
    add_bullet(doc, "2. Separação estrita entre identidade e regras de negócio: ", "o provedor externo cuida apenas de login e cadastro, enquanto o servidor Go valida o token, impõe papéis e controla todo acesso aos dados pedagógicos.")
    add_bullet(doc, "3. Avaliação de respostas e ocultação de glosas no servidor: ", "garante que o estudante receba feedback real sem poder inspecionar alternativas corretas ou respostas antecipadamente no navegador.")
    add_bullet(doc, "4. Corte de câmera automática e IA generativa no MVP: ", "evitou bloqueios por imprecisão tecnológica em expressões não manuais e riscos de alucinação linguística.")

    doc.add_heading("6.4 Uso de inteligência artificial", level=2)
    add_body(
        doc,
        "A plataforma entregue não emprega modelos de inteligência artificial em sua operação com estudantes ou instrutores. Durante o ciclo de engenharia, ferramentas de IA auxiliaram na organização arquitetural, escrita de código e auditorias, com verificação integral pela equipe via testes automatizados contra banco real e revisão contra as regras linguísticas e pedagógicas definidas.",
    )

    doc.add_heading("6.5 Testes de software", level=2)
    add_body(
        doc,
        "A verificação automatizada compreendeu testes unitários e de integração no servidor Go com detector de condições de corrida ativo e banco PostgreSQL 16 real, cobrindo: configuração, segurança de cabeçalhos, controle de taxa, verificação criptográfica de tokens, cálculo SM-2, ciclo editorial completo, bloqueio de edição cruzada entre instrutores, fluxo de homologação das jornadas de estudante e instrutor, e ensaio de carga proporcional com 200 requisições concorrentes (0 falhas e latência p95 de 125,26 ms). Na interface web, foram validados compilação estrita de tipos, análise de lint, ausência de emojis e de elementos interativos aninhados, além do build completo de produção.",
    )

    doc.add_heading("6.6 Repositório, licença e instalação", level=2)
    add_body(
        doc,
        "Todo o código, migrations, especificação OpenAPI e documentação encontram-se no repositório https://github.com/Rodrigueixon/projeto-aprender-libras (branch main). As instruções passo a passo para iniciar o banco, o servidor e a interface web estão documentadas no arquivo README.md e resumidas no Apêndice A.",
    )

    # 7 AVALIAÇÃO
    doc.add_heading("7 AVALIAÇÃO", level=1)

    doc.add_heading("7.1 Desenho da avaliação", level=2)
    add_table(
        doc,
        "Quadro 8 – Desenho multidimensional da avaliação do Sinaliza",
        ["Dimensão", "Pergunta avaliativa", "Método e instrumento", "Participantes", "Indicador"],
        [
            ["Qualidade técnica", "O software atende aos RNF de segurança, integridade e desempenho?", "Testes unitários e integração com banco real, detector de race, teste de carga e auditoria de dependências", "Equipe técnica", "0 falhas funcionais, 0 data races, p95 <= 300 ms"],
            ["Usabilidade", "Os fluxos principais funcionam de forma contínua e recuperável?", "Execução estruturada de jornadas reais de estudante e instrutor", "Equipe (QA e Produto)", "Conclusão integral das jornadas sem bloqueios"],
            ["Acessibilidade", "A interface opera sem mouse e sem áudio conforme WCAG 2.2 AA?", "Inspeção do HTML servido em produção, checagem de atalhos de teclado e semântica", "Equipe (UX e QA)", "0 aninhamentos inválidos, 0 emojis, skip link e foco visível"],
            ["Adequação pedagógica", "O software sustenta o cenário da Seção 3 com rigor linguístico?", "Verificação de fluxo de validação, ocultação de glosa, feedback e SM-2", "Equipe (Pedagogia e Design Instrucional)", "Bloqueio de rascunhos e priorização real de dificuldades"],
            ["Efeito na aprendizagem", "Há indícios de alcance dos objetivos de aprendizagem?", "Estudo exploratório planejado para aplicação futura com turma piloto", "Não aplicado nesta entrega", "Pré/pós-teste e análise de retenção após gravação dos vídeos"],
        ],
    )

    doc.add_heading("7.2 Procedimentos éticos", level=2)
    add_body(
        doc,
        "Não houve coleta de dados com participantes humanos externos durante esta fase da disciplina. Para a etapa futura de gravação audiovisual e avaliação empírica com estudantes, o projeto estabelece obrigatoriedade de termo de cessão de uso de imagem para sinalizadores surdos e modelos de Termo de Consentimento Livre e Esclarecido (Apêndice D), prevendo submissão ao Comitê de Ética em Pesquisa (Resolução CNS nº 510/2016) antes de eventual divulgação científica.",
    )

    doc.add_heading("7.3 Resultados", level=2)
    add_body(
        doc,
        "Os testes de qualidade técnica comprovaram estabilidade transacional e desempenho compatível com uso acadêmico (200 requisições concorrentes sem falhas, p95 = 125,26 ms). A auditoria identificou duas vulnerabilidades internas durante o desenvolvimento — ausência de validação de autoria em transições editoriais e falta de controle de taxa por IP — ambas corrigidas e cobertas por novos testes negativos. A análise de dependências apontou duas vulnerabilidades altas em pacotes do frontend que exigirão atualização de versão antes da abertura pública.",
    )
    add_body(
        doc,
        "Na dimensão de acessibilidade, a inspeção do HTML real servido pelo servidor web identificou sete ocorrências de botões dentro de links, que prejudicariam a navegação por teclado e leitores de tela; todas foram corrigidas e validadas em novo build. Na dimensão pedagógica, os testes comprovaram o funcionamento da retomada de lição interrompida, da explicação detalhada nos erros, do bloqueio de publicação de sinais não validados e da priorização de dificuldades no SM-2. O efeito empírico sobre a aprendizagem permanece como etapa futura dependente da produção dos vídeos reais.",
    )

    doc.add_heading("7.4 Divergências entre avaliadores", level=2)
    add_body(
        doc,
        "Durante as revisões internas, houve divergência inicial entre manter o módulo experimental de reconhecimento por webcam no escopo imediato ou adiá-lo; prevaleceu o entendimento pedagógico e de privacidade de que validar sinais apenas pela mão em webcam gera falsos negativos injustos ao ignorar expressões faciais e orientação espacial. Também houve ajuste de escopo na área de gestão web do instrutor, priorizando a solidez completa do servidor antes de expandir todos os formulários secundários da interface administrativa.",
    )

    # 8 DISCUSSÃO E LIMITAÇÕES
    doc.add_heading("8 DISCUSSÃO E LIMITAÇÕES", level=1)

    doc.add_heading("8.1 Resposta à questão orientadora", level=2)
    add_body(
        doc,
        "Com base nas evidências obtidas na Seção 7, responde-se à questão da Seção 1.3 afirmando que o Sinaliza oferece sustentação técnica e pedagógica consistente para o estudo autônomo de Libras no cenário proposto. Ao eliminar distrações competitivas, estruturar atividades pelos cinco parâmetros fonológicos, fornecer feedback explicativo imediato e condicionar a publicação à validação linguística, o software materializa o cenário planejado com segurança e acessibilidade, embora a comprovação do ganho efetivo de aprendizagem aguarde avaliação empírica com estudantes reais.",
    )

    doc.add_heading("8.2 O que o software faz e o que ele não faz", level=2)
    add_body(
        doc,
        "O software organiza cursos, reproduz vídeos em múltiplas velocidades, corrige atividades receptivas e estruturais com explicação, mantém um dicionário visual pesquisável, agenda revisões espaçadas e controla o fluxo de validação editorial. Ele não substitui a convivência comunicativa presencial com a comunidade surda, não corrige automaticamente a sinalização motora do aluno diante de uma câmera e perde sua eficácia pedagógica caso seja utilizado com vídeos mal enquadrados ou conteúdos não revisados por educadores fluentes.",
    )

    doc.add_heading("8.3 Limitações", level=2)
    add_bullet(doc, "Do produto: ", "acervo definitivo de vídeos ainda não gravado em estúdio; formulários web dedicados para criação de unidades e exercícios ainda restritos à camada de serviço; páginas legais de Termos e Privacidade e atualização de dependências de frontend pendentes antes da abertura pública.")
    add_bullet(doc, "Da avaliação: ", "testes conduzidos pela equipe em ambiente controlado, sem ensaio empírico com turma real nem sessão presencial com usuários de leitores de tela.")
    add_bullet(doc, "Do processo: ", "a herança inicial de um protótipo estático com mecânicas gamificadas demandou esforço adicional de auditoria e limpeza antes da consolidação do núcleo educacional.")

    # 9 CONSIDERAÇÕES FINAIS
    doc.add_heading("9 CONSIDERAÇÕES FINAIS", level=1)
    add_body(
        doc,
        "Partindo dos obstáculos enfrentados por iniciantes ao estudar Libras em materiais estáticos ou aplicativos centrados em tradução literal e gamificação punitiva, o projeto concebeu e implementou o Sinaliza para atender a um cenário de microaprendizagem visual-first, acessível e validada. O objetivo geral foi alcançado no âmbito de protótipo funcional completo, cumprindo os objetivos específicos OE1 (análise de cenário e requisitos), OE2 (arquitetura e modelagem pedagógica), OE3 (implementação ponta a ponta com persistência real) e parcialmente o OE4 (qualidade técnica, segurança, acessibilidade e homologação de jornadas concluídas, restando a avaliação empírica com estudantes).",
    )
    add_body(
        doc,
        "A principal contribuição do projeto reside em demonstrar como decisões de engenharia podem servir diretamente ao rigor linguístico e à inclusão, sem inflar a interface com recursos supérfluos. Como trabalhos futuros imediatos e viáveis, propõem-se: (1) gravação e validação do primeiro curso completo de Libras A1 em parceria com sinalizadores surdos e docentes da área; (2) estudo piloto de usabilidade e aprendizagem com estudantes universitários; (3) conclusão dos formulários web de autoria de unidades e exercícios na área do instrutor; e (4) atualização das dependências web e publicação formal dos documentos de privacidade.",
    )

    doc.add_page_break()

    # -------------------------------------------------------------------------
    # REFERÊNCIAS (ABNT NBR 6023:2018 — título centralizado, alinhamento à esquerda, espaço simples, negrito no título)
    # -------------------------------------------------------------------------
    add_unnumbered_title(doc, "REFERÊNCIAS")
    add_reference(
        doc,
        "ASSOCIAÇÃO BRASILEIRA DE NORMAS TÉCNICAS. ",
        "NBR 14724",
        ": informação e documentação: trabalhos acadêmicos: apresentação. Rio de Janeiro: ABNT, 2011. †",
    )
    add_reference(
        doc,
        "ASSOCIAÇÃO BRASILEIRA DE NORMAS TÉCNICAS. ",
        "NBR 10520",
        ": informação e documentação: citações em documentos: apresentação. Rio de Janeiro: ABNT, 2023. †",
    )
    add_reference(
        doc,
        "BRASIL. ",
        "Lei nº 10.436, de 24 de abril de 2002",
        ". Dispõe sobre a Língua Brasileira de Sinais - Libras e dá outras providências. Brasília, DF: Presidência da República, 2002.",
    )
    add_reference(
        doc,
        "BRASIL. ",
        "Decreto nº 5.626, de 22 de dezembro de 2005",
        ". Regulamenta a Lei nº 10.436, de 24 de abril de 2002. Brasília, DF: Presidência da República, 2005.",
    )
    add_reference(
        doc,
        "BRASIL. ",
        "Lei nº 13.146, de 6 de julho de 2015",
        ". Institui a Lei Brasileira de Inclusão da Pessoa com Deficiência (Estatuto da Pessoa com Deficiência). Brasília, DF: Presidência da República, 2015.",
    )
    add_reference(
        doc,
        "BRASIL. ",
        "Lei nº 13.709, de 14 de agosto de 2018",
        ". Lei Geral de Proteção de Dados Pessoais (LGPD). Brasília, DF: Presidência da República, 2018.",
    )
    add_reference(
        doc,
        "FELIPE, Tanya Amara. ",
        "Libras em contexto",
        ": curso básico. 8. ed. Rio de Janeiro: WalPrint Gráfica e Editora, 2007. †",
    )
    add_reference(
        doc,
        "FERREIRA BRITO, Lucinda. ",
        "Por uma gramática de línguas de sinais",
        ". Rio de Janeiro: Tempo Brasileiro, 1995. †",
    )
    add_reference(
        doc,
        "QUADROS, Ronice Müller de; KARNOPP, Lodenir Becker. ",
        "Língua de sinais brasileira",
        ": estudos linguísticos. Porto Alegre: Artmed, 2004.",
    )
    add_reference(
        doc,
        "SINALIZA. Versão 0.1.0. Vitória da Conquista: UESB, 2026. Disponível em: https://github.com/Rodrigueixon/projeto-aprender-libras. Acesso em: 1 dez. 2026.",
        "",
        "",
    )
    add_reference(
        doc,
        "TCHOUNIKINE, Pierre. ",
        "Computer science and educational software design",
        ": a resource for multidisciplinary work in technology enhanced learning. Berlin: Springer, 2011.",
    )
    add_reference(
        doc,
        "VALENTE, José Armando (org.). ",
        "O computador na sociedade do conhecimento",
        ". Campinas: UNICAMP/NIED, 1999. †",
    )

    doc.add_page_break()

    # -------------------------------------------------------------------------
    # APÊNDICES (título centralizado conforme ABNT NBR 14724)
    # -------------------------------------------------------------------------
    add_unnumbered_title(doc, "APÊNDICES")

    doc.add_heading("Apêndice A – Manual resumido do usuário e instalação", level=2)
    add_body(
        doc,
        "Estudante: acessar o catálogo de cursos (/courses), criar conta (/register) ou entrar (/login), matricular-se no curso desejado, acompanhar a trilha (/learn), resolver lições (/lesson/[id]) utilizando mouse ou teclado (1-4, Enter, Barra de Espaço e Esc), consultar sinais (/dictionary), realizar revisões espaçadas (/review) e ajustar preferências de acessibilidade (/profile). Instrutor e Administrador: acessar o estúdio editorial (/studio) para cadastrar cursos, submeter conteúdos à revisão, aprovar validações e publicar. A instalação local completa encontra-se detalhada no arquivo README.md do repositório.",
    )

    doc.add_heading("Apêndice B – Especificação de requisitos e contratos", level=2)
    add_body(
        doc,
        "Os documentos completos de requisitos e contratos encontram-se no repositório em docs/product/PRODUCT_SPECIFICATION.md, docs/product/USER_JOURNEYS.md, docs/product/FUNCTIONAL_REQUIREMENTS.md, docs/product/NON_FUNCTIONAL_REQUIREMENTS.md e backend/api/openapi.yaml.",
    )

    doc.add_heading("Apêndice C – Instrumentos de avaliação e homologação", level=2)
    add_body(
        doc,
        "Os roteiros automatizados de homologação, auditoria técnica e teste de carga encontram-se em backend/tests/homologation_journeys_test.go, backend/tests/concurrency_load_test.go, docs/quality/FINAL_QUALITY_AUDIT.md e docs/release/PRODUCT_HOMOLOGATION.md.",
    )

    doc.add_heading("Apêndice D – Termos de consentimento e cessão de imagem", level=2)
    add_body(
        doc,
        "Modelos em branco de Termo de Consentimento Livre e Esclarecido (TCLE) para estudos piloto e Termo de Cessão de Uso de Imagem para sinalizadores surdos deverão ser incorporados antes da coleta empírica e da gravação do acervo oficial.",
    )

    doc.add_heading("Apêndice E – Registro das iterações e decisões arquiteturais", level=2)
    add_body(
        doc,
        "O registro histórico das decisões arquiteturais e pedagógicas encontra-se em docs/architecture/ (ADR-001 a ADR-005), docs/AUDITORIA_INICIAL_E_ROADMAP.md e docs/FLUXO_DE_TRABALHO_E_ORQUESTRACAO.md.",
    )

    doc.add_heading("Apêndice F – Pendências de verificação (itens marcados com †)", level=2)
    add_table(
        doc,
        "Quadro 9 – Lista de itens marcados com † para verificação em fonte primária",
        ["Item marcado com †", "Local no relatório", "Fonte a consultar", "Estado"],
        [
            ["VALENTE (1999) – classificação de softwares", "Seção 2.1 e Referências", "Obra original UNICAMP/NIED (paginação e ISBN)", "Pendente de conferência física/PDF"],
            ["FERREIRA BRITO (1995) e FELIPE (2007)", "Seção 2.3 e Referências", "Edição exata e paginação dos livros citados", "Pendente de conferência em fonte primária"],
            ["Trabalhos correlatos (VLibras, Hand Talk, ProDeaf, Capovilla)", "Seção 2.4 (Quadro 2)", "Artigos completos da RBIE, RENOTE, CBIE e SciELO com autores e anos específicos", "Pendente de ficha bibliográfica detalhada"],
            ["ABNT NBR 14724 e NBR 10520", "Referências", "Catálogo oficial ABNT (versão vigente 2011/2023)", "Pendente de conferência de edição vigente"],
        ],
    )

    doc.add_page_break()

    add_unnumbered_title(doc, "ANEXOS")
    add_body(
        doc,
        "Espaço reservado para documentos de terceiros, tais como eventual parecer do Comitê de Ética em Pesquisa, autorizações institucionais e licenças de recursos audiovisuais externos.",
    )

    os.makedirs(os.path.dirname(output_path), exist_ok=True)
    doc.save(output_path)


def extract_page_map(pdf_path: str) -> tuple[dict[str, str], dict[str, str]]:
    txt = subprocess.check_output(["pdftotext", pdf_path, "-"], text=True)
    pages = txt.split("\f")

    toc_pages: dict[str, str] = {}
    quadros_pages: dict[str, str] = {}

    intro_start_idx = 0
    for idx, page_txt in enumerate(pages):
        if "SUMÁRIO" in page_txt or "LISTA DE QUADROS" in page_txt:
            continue
        if "1 INTRODUÇÃO" in page_txt:
            intro_start_idx = idx
            break

    # Na ABNT NBR 14724, a capa (idx=0) NÃO é contada; a folha de rosto (idx=1) é a página 1.
    # Portanto, o número ABNT da página exibida é exatamente `idx` (para idx >= 1)!
    for _, marker, _, _ in TOC_STRUCTURE:
        for idx in range(intro_start_idx, len(pages)):
            if marker in pages[idx]:
                toc_pages[marker] = str(idx)
                break

    for _, prefix in QUADROS_STRUCTURE:
        for idx in range(intro_start_idx, len(pages)):
            if prefix in pages[idx]:
                quadros_pages[prefix] = str(idx)
                break

    return toc_pages, quadros_pages


if __name__ == "__main__":
    out_docx = "/home/johnson/www/software-educativo-uesb/projeto-aprender-libras/docs/release/RELATORIO_FINAL_SINALIZA_UESB.docx"
    out_dir = os.path.dirname(out_docx)
    out_pdf = out_docx.replace(".docx", ".pdf")

    build_report(out_docx, {}, {})
    subprocess.run(
        ["libreoffice", "--headless", "--convert-to", "pdf", out_docx, "--outdir", out_dir],
        check=True,
        stdout=subprocess.DEVNULL,
    )
    toc_map, quadros_map = extract_page_map(out_pdf)

    build_report(out_docx, toc_map, quadros_map)
    subprocess.run(
        ["libreoffice", "--headless", "--convert-to", "pdf", out_docx, "--outdir", out_dir],
        check=True,
        stdout=subprocess.DEVNULL,
    )
    print("ABNT_READY:", out_docx, "TOC_ITEMS:", len(toc_map), "QUADROS:", len(quadros_map))
