import asyncio, glob, os, sys, re
from playwright.async_api import async_playwright
async def main(names):
    async with async_playwright() as p:
        br = await p.chromium.launch(args=["--no-sandbox"])
        for f in names:
            svg = open(f).read(); m = re.search(r'width="(\d+)" height="(\d+)"', svg); w, h = int(m[1]), int(m[2])
            pg = await br.new_page(viewport={"width": w, "height": h}, device_scale_factor=2)
            await pg.set_content(f"<html><body style='margin:0'>{svg}</body></html>")
            await pg.screenshot(path=f.replace(".svg", ".png"), clip={"x": 0, "y": 0, "width": w, "height": h})
            await pg.close()
        await br.close()
asyncio.run(main(sys.argv[1:] or glob.glob("out/*.svg")))
