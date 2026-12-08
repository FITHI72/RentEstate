# Генератор диаграмм

Каждая диаграмма описана Python-скриптом `d0*.py` на основе мини-библиотеки `dlib.py`.
Из одного описания получаются SVG/PNG для отчёта и редактируемый файл draw.io (`.drawio`).

```bash
pip install playwright && playwright install chromium
python d01_usecase.py    # → out/01_usecase.svg и out/01_usecase.drawio
python render.py         # SVG → PNG
```
