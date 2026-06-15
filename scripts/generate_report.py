from __future__ import annotations

from pathlib import Path

from docx import Document
from docx.enum.section import WD_SECTION
from docx.enum.text import WD_ALIGN_PARAGRAPH, WD_TAB_ALIGNMENT, WD_TAB_LEADER
from docx.shared import Cm, Pt, RGBColor
from docx.oxml import OxmlElement
from docx.oxml.ns import qn


ROOT = Path(__file__).resolve().parents[1]
OUT = ROOT / "docs" / "Гиппиус-АСД-КП-2026.docx"
SCREENSHOTS = ROOT / "screenshots"


def set_run_font(run, size=14, bold=False, italic=False, name="Times New Roman"):
    run.font.name = name
    run.font.size = Pt(size)
    run.font.bold = bold
    run.font.italic = italic


def add_paragraph(doc, text="", style=None, align=None, first_line=True):
    p = doc.add_paragraph(style=style)
    if align is not None:
        p.alignment = align
    if first_line:
        p.paragraph_format.first_line_indent = Cm(1.25)
    p.paragraph_format.line_spacing = 1.5
    p.paragraph_format.space_after = Pt(0)
    run = p.add_run(text)
    set_run_font(run)
    return p


def add_heading(doc, text, level=1):
    p = doc.add_heading(text, level=level)
    p.alignment = WD_ALIGN_PARAGRAPH.LEFT
    p.paragraph_format.first_line_indent = Cm(0)
    p.paragraph_format.space_before = Pt(12 if level == 1 else 6)
    p.paragraph_format.space_after = Pt(6)
    for run in p.runs:
        set_run_font(run, size=16 if level == 1 else 14, bold=True)
        run.font.color.rgb = RGBColor(0, 0, 0)
    return p


def add_center(doc, text, size=14, bold=False, space_after=0):
    p = doc.add_paragraph()
    p.alignment = WD_ALIGN_PARAGRAPH.CENTER
    p.paragraph_format.space_after = Pt(space_after)
    run = p.add_run(text)
    set_run_font(run, size=size, bold=bold)
    return p


def add_left(doc, text, size=14, bold=False, first_line=False, line_spacing=1.0):
    p = doc.add_paragraph()
    p.alignment = WD_ALIGN_PARAGRAPH.LEFT
    p.paragraph_format.space_after = Pt(0)
    p.paragraph_format.line_spacing = line_spacing
    if first_line:
        p.paragraph_format.first_line_indent = Cm(1.25)
    run = p.add_run(text)
    set_run_font(run, size=size, bold=bold)
    return p


def add_table(doc, rows, widths=None):
    table = doc.add_table(rows=1, cols=len(rows[0]))
    table.style = "Table Grid"
    hdr = table.rows[0].cells
    for i, value in enumerate(rows[0]):
        hdr[i].text = value
        for p in hdr[i].paragraphs:
            for run in p.runs:
                set_run_font(run, size=12, bold=True)
    for row in rows[1:]:
        cells = table.add_row().cells
        for i, value in enumerate(row):
            cells[i].text = value
            for p in cells[i].paragraphs:
                for run in p.runs:
                    set_run_font(run, size=12)
    if widths:
        for row in table.rows:
            for idx, width in enumerate(widths):
                row.cells[idx].width = Cm(width)
    doc.add_paragraph()
    return table


def add_figure(doc, filename, caption):
    path = SCREENSHOTS / filename
    p = doc.add_paragraph()
    p.alignment = WD_ALIGN_PARAGRAPH.CENTER
    run = p.add_run()
    run.add_picture(str(path), width=Cm(16.2))
    cap = doc.add_paragraph()
    cap.alignment = WD_ALIGN_PARAGRAPH.CENTER
    cap.paragraph_format.first_line_indent = Cm(0)
    cap.paragraph_format.space_after = Pt(6)
    r = cap.add_run(caption)
    set_run_font(r, size=12, italic=True)


def add_code_listing(doc, path):
    add_heading(doc, path.name, level=2)
    text = path.read_text(encoding="utf-8")
    for line in text.splitlines():
        p = doc.add_paragraph()
        p.paragraph_format.first_line_indent = Cm(0)
        p.paragraph_format.line_spacing = 1.0
        p.paragraph_format.space_after = Pt(0)
        run = p.add_run(line if line else " ")
        set_run_font(run, size=8, name="Consolas")


def configure(doc):
    section = doc.sections[0]
    section.top_margin = Cm(2)
    section.bottom_margin = Cm(2)
    section.left_margin = Cm(3)
    section.right_margin = Cm(1.5)
    for style_name in ["Normal", "Body Text"]:
        style = doc.styles[style_name]
        style.font.name = "Times New Roman"
        style.font.size = Pt(14)
    section.different_first_page_header_footer = True
    footer = section.footer.paragraphs[0]
    footer.alignment = WD_ALIGN_PARAGRAPH.CENTER
    run = footer.add_run()
    begin = OxmlElement("w:fldChar")
    begin.set(qn("w:fldCharType"), "begin")
    instr = OxmlElement("w:instrText")
    instr.set(qn("xml:space"), "preserve")
    instr.text = "PAGE"
    end = OxmlElement("w:fldChar")
    end.set(qn("w:fldCharType"), "end")
    run._r.append(begin)
    run._r.append(instr)
    run._r.append(end)
    set_run_font(run, size=12)


def title_page(doc):
    add_center(doc, "МИНИСТЕРСТВО НАУКИ И ВЫСШЕГО ОБРАЗОВАНИЯ РОССИЙСКОЙ ФЕДЕРАЦИИ", size=13)
    add_center(doc, "федеральное государственное автономное образовательное учреждение высшего образования", size=12)
    add_center(doc, "«САНКТ-ПЕТЕРБУРГСКИЙ ГОСУДАРСТВЕННЫЙ УНИВЕРСИТЕТ\nАЭРОКОСМИЧЕСКОГО ПРИБОРОСТРОЕНИЯ»", size=13)
    add_center(doc, "КАФЕДРА №43", size=14)
    add_left(doc, "ОТЧЕТ ЗАЩИЩЕН С ОЦЕНКОЙ ____________________", size=14)
    add_left(doc, "ПРЕПОДАВАТЕЛЬ", size=14)
    add_left(doc, "старший преподаватель      _____________      Павлов Е. В.", size=14)
    add_center(doc, "должность, уч. степень, звание     подпись, дата     инициалы, фамилия", size=10)
    add_center(doc, "ОТЧЕТ ПО", size=14)
    add_center(doc, "КУРСОВОМУ ПРОЕКТУ", size=14)
    add_center(
        doc,
        "ТЕМА: Использование заданных структур данных и алгоритмов при разработке программного обеспечения информационной системы",
        size=12,
    )
    add_center(doc, "по дисциплине: «Алгоритмы и структуры данных»", size=12)
    add_left(doc, "РАБОТУ ВЫПОЛНИЛ", size=14)
    add_left(doc, "СТУДЕНТ ГР. №  4432Кз      _____________      Гиппиус К. Г.", size=14)
    add_center(doc, "подпись, дата          инициалы, фамилия", size=10)
    doc.add_paragraph()
    add_center(doc, "Санкт-Петербург", size=14)
    add_center(doc, "2026 год", size=14)
    doc.add_page_break()


def content(doc):
    add_heading(doc, "Содержание", 1)
    toc_rows = [
        ("Введение", "3"),
        ("1 Постановка задачи и описание варианта", "3"),
        ("2 Используемые алгоритмы и структуры данных", "4"),
        ("3 Описание программы", "6"),
        ("4 Тестирование программы", "7"),
        ("Заключение", "10"),
        ("Список использованных источников", "10"),
        ("Приложение А. Листинг программы", "12"),
    ]
    for title, page in toc_rows:
        p = doc.add_paragraph()
        p.paragraph_format.first_line_indent = Cm(0)
        p.paragraph_format.line_spacing = 1.5
        p.paragraph_format.space_after = Pt(0)
        p.paragraph_format.tab_stops.add_tab_stop(Cm(16), WD_TAB_ALIGNMENT.RIGHT, WD_TAB_LEADER.DOTS)
        r = p.add_run(title)
        set_run_font(r)
        r = p.add_run("\t" + page)
        set_run_font(r)
    doc.add_page_break()

    add_heading(doc, "Введение", 1)
    add_paragraph(doc, "Разработка информационных систем требует не только выбора языка программирования и организации пользовательского интерфейса, но и продуманного способа хранения, поиска и обработки данных. В задачах, где требуется работать с клиентами, объектами учета и операциями между ними, эффективность программы во многом определяется тем, насколько корректно подобраны структуры данных и алгоритмы.")
    add_paragraph(doc, "Цель курсового проекта состоит в изучении структур данных и алгоритмов их обработки, а также в получении практических навыков их использования при разработке программного обеспечения. В рамках работы реализована консольная информационная система для бюро проката автомобилей. Такой формат интерфейса позволяет сосредоточить внимание на алгоритмической части проекта: АВЛ-дереве, хеш-таблице, списке, сортировке и поиске.")
    add_paragraph(doc, "Программа написана на языке Go. В ней реализованы операции регистрации клиентов, учета автомобилей, оформления выдачи и возврата автомобиля, поиска данных, а также проверки ограничений, связанных с ремонтом, наличием автомобиля и активными выдачами.")

    add_heading(doc, "Постановка задачи и описание варианта", 1)
    add_paragraph(doc, "Индивидуальный вариант определяется по трем последним цифрам студенческого билета. Для номера 235 получены следующие компоненты задания.")
    add_table(doc, [
        ["Компонент", "Расчет", "Значение"],
        ["Предметная область", "235 mod 6 = 1", "Обслуживание клиентов в бюро проката автомобилей"],
        ["Метод хеширования", "235 mod 4 = 3", "Закрытое хеширование с двойным хешированием"],
        ["Метод сортировки", "235 mod 7 = 4", "Быстрая сортировка Хоара"],
        ["Вид списка", "235 mod 5 = 0", "Линейный однонаправленный список"],
        ["Метод обхода дерева", "235 mod 3 = 1", "Обратный обход"],
        ["Поиск слова в тексте", "235 mod 2 = 1", "Прямой поиск"],
    ], widths=[5, 4, 7])
    add_paragraph(doc, "Информационная система должна обеспечивать ввод, хранение, обработку и вывод данных о клиентах, автомобилях, а также об операциях выдачи автомобилей на прокат и возврата от клиентов.")
    add_paragraph(doc, "Данные о клиентах включают номер водительского удостоверения, ФИО, паспортные данные и адрес. Номер водительского удостоверения используется как ключ и должен соответствовать формату RR AA NNNNNN. Данные клиентов организованы в виде АВЛ-дерева поиска.")
    add_paragraph(doc, "Данные об автомобилях включают государственный регистрационный номер, марку, цвет, год выпуска и признак наличия. Государственный номер является ключом хеш-таблицы и соответствует формату ANNNAA-NN. Для разрешения коллизий применяется закрытое хеширование с двойным хешированием.")
    add_paragraph(doc, "Данные о выдаче автомобиля содержат номер водительского удостоверения клиента, государственный регистрационный номер автомобиля, дату выдачи и дату возврата. Эти записи организованы в виде линейного однонаправленного списка, упорядоченного по государственному номеру автомобиля.")

    add_heading(doc, "Используемые алгоритмы и структуры данных", 1)
    add_heading(doc, "АВЛ-дерево", 2)
    add_paragraph(doc, "АВЛ-дерево представляет собой самобалансирующееся дерево поиска. Для каждого узла поддерживается высота поддерева, а после вставки или удаления вычисляется баланс. Если разность высот правого и левого поддеревьев выходит за допустимые пределы, выполняется одинарный или двойной поворот. В проекте АВЛ-дерево используется для хранения клиентов по номеру водительского удостоверения.")
    add_paragraph(doc, "Поиск по ключу в таком дереве выполняется за O(log n) при сохранении сбалансированности структуры. Обход дерева для поиска клиента по фрагментам ФИО или адреса осуществляется обратным способом, что соответствует варианту задания.")
    add_heading(doc, "Хеш-таблица с двойным хешированием", 2)
    add_paragraph(doc, "Хеш-таблица применяется для хранения автомобилей по государственному регистрационному номеру. В качестве метода разрешения коллизий используется закрытое хеширование с двойным хешированием. Первая хеш-функция определяет начальную позицию, а вторая задает шаг последовательного поиска свободной ячейки.")
    add_paragraph(doc, "При заполнении таблицы более чем на семьдесят процентов выполняется расширение массива с переносом существующих записей. Удаление реализовано с использованием специального состояния ячейки, что позволяет не нарушать цепочки пробирования.")
    add_heading(doc, "Линейный однонаправленный список", 2)
    add_paragraph(doc, "Список используется для хранения активных выдач автомобилей. Каждый узел содержит данные о выдаче и ссылку на следующий узел. После добавления новой записи список преобразуется во временный массив, сортируется по государственному номеру автомобиля и затем собирается обратно в однонаправленную цепочку.")
    add_heading(doc, "Быстрая сортировка Хоара", 2)
    add_paragraph(doc, "Для упорядочивания выдач используется быстрая сортировка с разбиением Хоара. Алгоритм выбирает опорный элемент, перемещает элементы с меньшими и большими ключами относительно него, после чего рекурсивно сортирует две части массива. В среднем сложность алгоритма составляет O(n log n).")
    add_heading(doc, "Прямой поиск", 2)
    add_paragraph(doc, "Прямой поиск фрагмента в строке реализован последовательным сравнением образца с каждым возможным положением в тексте. Этот алгоритм используется при поиске клиентов по фрагментам ФИО или адреса, а также при поиске автомобилей по марке.")

    add_heading(doc, "Описание программы", 1)
    add_paragraph(doc, "Программа состоит из нескольких файлов, каждый из которых отвечает за отдельную часть реализации. Такой подход упрощает чтение кода и демонстрацию проекта при защите.")
    add_table(doc, [
        ["Файл", "Назначение"],
        ["internal/domain/models.go", "Описание структур Client, Car и Rental"],
        ["internal/ds/avl.go", "Реализация АВЛ-дерева клиентов"],
        ["internal/ds/hashtable.go", "Реализация хеш-таблицы автомобилей"],
        ["internal/ds/rental_list.go", "Реализация однонаправленного списка выдач"],
        ["internal/algorithms/algorithms.go", "Прямой поиск и быстрая сортировка Хоара"],
        ["internal/service/service.go", "Бизнес-операции информационной системы"],
        ["internal/service/storage.go", "Сохранение и загрузка данных в JSON"],
        ["internal/validation/validation.go", "Проверка форматов ключевых полей"],
        ["internal/ui/ui.go", "Консольный интерфейс"],
        ["cmd/course_project/main.go", "Точка входа"],
    ], widths=[4, 11])
    add_paragraph(doc, "Консольное меню содержит все операции, предусмотренные заданием: регистрацию и удаление клиентов, просмотр и очистку данных, поиск по ключу и фрагменту, добавление и удаление автомобилей, поиск по номеру и марке, отправку автомобиля в ремонт, возврат из ремонта, выдачу клиенту и возврат автомобиля.")
    add_paragraph(doc, "В программе предусмотрены проверки бизнес-ограничений. Нельзя удалить клиента, если за ним числится выданный автомобиль. Нельзя удалить автомобиль, если он находится в активной выдаче. Автомобиль можно выдать только при наличии признака доступности. Отправка в ремонт и возврат из ремонта корректируют это состояние.")

    add_heading(doc, "Тестирование программы", 1)
    add_paragraph(doc, "Проверка проекта выполнялась двумя способами: модульными тестами Go и демонстрационными сценариями консольного интерфейса. Модульные тесты покрывают прямой поиск, быструю сортировку, операции АВЛ-дерева, хеш-таблицы, выдачу и возврат автомобиля, а также сохранение и загрузку данных.")
    add_table(doc, [
        ["Проверка", "Результат"],
        ["go test ./...", "Тесты успешно пройдены"],
        ["go build -o course_project.exe ./cmd/course_project", "Исполняемый файл успешно собран"],
        ["Демонстрационный сценарий выдачи и возврата", "Ошибок не обнаружено"],
    ], widths=[7, 8])
    figures = [
        ("01_menu.png", "Рисунок 1 — Главное меню программы"),
        ("02_demo_data.png", "Рисунок 2 — Добавление демонстрационных данных и просмотр записей"),
        ("03_client_license_search.png", "Рисунок 3 — Поиск клиента по номеру водительского удостоверения"),
        ("04_client_fragment_search.png", "Рисунок 4 — Поиск клиента по фрагменту ФИО или адреса"),
        ("05_car_number_search.png", "Рисунок 5 — Поиск автомобиля по государственному номеру"),
        ("06_car_brand_search.png", "Рисунок 6 — Поиск автомобиля по марке"),
        ("07_issue_rental.png", "Рисунок 7 — Регистрация выдачи автомобиля клиенту"),
        ("08_blocked_delete.png", "Рисунок 8 — Обработка запрета удаления при активной выдаче"),
        ("09_repair_flow.png", "Рисунок 9 — Отправка автомобиля в ремонт и возврат из ремонта"),
        ("10_return_rental.png", "Рисунок 10 — Регистрация возврата автомобиля"),
        ("11_save_load.png", "Рисунок 11 — Сохранение и загрузка данных"),
    ]
    for filename, caption in figures:
        add_figure(doc, filename, caption)

    add_heading(doc, "Заключение", 1)
    add_paragraph(doc, "В результате выполнения курсового проекта была разработана консольная информационная система для предметной области «Обслуживание клиентов в бюро проката автомобилей». В программе реализованы все основные операции, предусмотренные индивидуальным вариантом задания: учет клиентов, учет автомобилей, поиск, выдача и возврат автомобилей, а также обработка ситуаций, при которых удаление или изменение состояния объекта недопустимо.")
    add_paragraph(doc, "В ходе реализации использованы заданные структуры данных и алгоритмы: АВЛ-дерево, хеш-таблица с закрытым хешированием и двойным хешированием, линейный однонаправленный список, быстрая сортировка Хоара, обратный обход дерева и прямой поиск фрагмента в строке. Дополнительно реализовано сохранение и восстановление данных из JSON-файла, что повышает практическую применимость программы.")
    add_paragraph(doc, "Проведенное тестирование подтвердило корректность ключевых алгоритмов и основных пользовательских сценариев. Полученная программа соответствует заданному варианту и может быть использована для демонстрации работы изученных структур данных и алгоритмов.")

    add_heading(doc, "Список использованных источников", 1)
    sources = [
        "Матьяш В. А., Рогачев С. А. Алгоритмы и структуры данных: учебное пособие. СПб.: ГУАП, 2021.",
        "Кормен Т. Х., Лейзерсон Ч. И., Ривест Р. Л., Штайн К. Алгоритмы: построение и анализ. М.: Вильямс, 2013.",
        "Вирт Н. Алгоритмы и структуры данных. СПб.: Невский Диалект, 2001.",
        "Документация языка Go. URL: https://go.dev/doc/.",
    ]
    for source in sources:
        add_paragraph(doc, source, first_line=False)

    doc.add_section(WD_SECTION.NEW_PAGE)
    add_heading(doc, "Приложение А. Листинг программы", 1)
    files = [
        "internal/domain/models.go",
        "internal/algorithms/algorithms.go",
        "internal/ds/avl.go",
        "internal/ds/hashtable.go",
        "internal/ds/rental_list.go",
        "internal/service/service.go",
        "internal/service/storage.go",
        "internal/validation/validation.go",
        "internal/ui/ui.go",
        "cmd/course_project/main.go",
    ]
    for name in files:
        add_code_listing(doc, ROOT / name)


def main():
    doc = Document()
    configure(doc)
    title_page(doc)
    content(doc)
    doc.save(OUT)
    print(OUT)


if __name__ == "__main__":
    main()
