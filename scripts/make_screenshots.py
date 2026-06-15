from __future__ import annotations

import subprocess
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont


ROOT = Path(__file__).resolve().parents[1]
OUT = ROOT / "screenshots"
OUT.mkdir(exist_ok=True)


MENU_PREFIXES = tuple(str(i) + "." for i in range(1, 21))


def run_app(commands: str) -> str:
    proc = subprocess.run(
        ["go", "run", "./cmd/course_project"],
        cwd=ROOT,
        input=commands.encode("utf-8"),
        stdout=subprocess.PIPE,
        stderr=subprocess.STDOUT,
        check=True,
    )
    return proc.stdout.decode("utf-8", errors="replace").replace("\r\n", "\n")


def scenario_lines(output: str) -> list[str]:
    result: list[str] = []
    skip_exact = {
        "=== Бюро проката автомобилей ===",
        "0. Выход",
        "Выберите действие:",
        "Работа завершена.",
    }
    for raw in output.splitlines():
        line = raw.strip()
        if not line:
            continue
        if line in skip_exact:
            continue
        if line.startswith(MENU_PREFIXES):
            continue
        result.append(line)
    return result


def load_font(size: int) -> ImageFont.FreeTypeFont | ImageFont.ImageFont:
    candidates = [
        Path("C:/Windows/Fonts/consola.ttf"),
        Path("C:/Windows/Fonts/cour.ttf"),
        Path("/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"),
    ]
    for path in candidates:
        if path.exists():
            return ImageFont.truetype(str(path), size)
    return ImageFont.load_default()


def wrap_line(line: str, width: int = 94) -> list[str]:
    if len(line) <= width:
        return [line]
    chunks: list[str] = []
    current = ""
    for word in line.split(" "):
        if len(current) + len(word) + 1 <= width:
            current = f"{current} {word}".strip()
        else:
            if current:
                chunks.append(current)
            current = word
    if current:
        chunks.append(current)
    return chunks


def render(name: str, title: str, lines: list[str]) -> None:
    font = load_font(22)
    title_font = load_font(26)
    wrapped: list[str] = []
    for line in lines:
        wrapped.extend(wrap_line(line))

    margin = 34
    line_height = 31
    width = 1320
    height = margin * 2 + 46 + line_height * max(1, len(wrapped))
    image = Image.new("RGB", (width, height), "white")
    draw = ImageDraw.Draw(image)
    draw.text((margin, margin), title, fill=(20, 20, 20), font=title_font)
    draw.line((margin, margin + 38, width - margin, margin + 38), fill=(210, 210, 210), width=2)
    y = margin + 58
    for line in wrapped:
        draw.text((margin, y), line, fill=(25, 25, 25), font=font)
        y += line_height
    image.save(OUT / name)


def main() -> None:
    render(
        "01_menu.png",
        "Главное меню программы",
        run_app("0\n").splitlines()[:23],
    )

    scenarios = [
        (
            "02_demo_data.png",
            "Добавление демонстрационных данных и просмотр",
            "18\n3\n9\n0\n",
        ),
        (
            "03_client_license_search.png",
            "Поиск клиента по номеру водительского удостоверения",
            "18\n15\n78 АВ 123456\nА123ВС-78\n28.05.2026\n30.05.2026\n5\n78 АВ 123456\n0\n",
        ),
        (
            "04_client_fragment_search.png",
            "Поиск клиента по фрагменту ФИО или адреса",
            "18\n6\nНевский\n0\n",
        ),
        (
            "05_car_number_search.png",
            "Поиск автомобиля по государственному номеру",
            "18\n15\n78 АВ 123456\nА123ВС-78\n28.05.2026\n30.05.2026\n11\nА123ВС-78\n0\n",
        ),
        (
            "06_car_brand_search.png",
            "Поиск автомобиля по марке",
            "18\n12\nKia\n0\n",
        ),
        (
            "07_issue_rental.png",
            "Выдача автомобиля клиенту",
            "18\n15\n78 АВ 123456\nА123ВС-78\n28.05.2026\n30.05.2026\n17\n0\n",
        ),
        (
            "08_blocked_delete.png",
            "Запрет удаления при активной выдаче",
            "18\n15\n78 АВ 123456\nА123ВС-78\n28.05.2026\n30.05.2026\n2\n78 АВ 123456\n8\nА123ВС-78\n0\n",
        ),
        (
            "09_repair_flow.png",
            "Отправка автомобиля в ремонт и возврат из ремонта",
            "18\n13\nМ456ОН-47\n9\n14\nМ456ОН-47\n9\n0\n",
        ),
        (
            "10_return_rental.png",
            "Возврат автомобиля клиентом",
            "18\n15\n78 АВ 123456\nА123ВС-78\n28.05.2026\n30.05.2026\n16\nА123ВС-78\n17\n0\n",
        ),
        (
            "11_save_load.png",
            "Сохранение и загрузка данных",
            "18\n19\ndata.json\n20\ndata.json\n3\n0\n",
        ),
    ]

    for filename, title, commands in scenarios:
        lines = scenario_lines(run_app(commands))
        render(filename, title, lines[:34])


if __name__ == "__main__":
    main()
