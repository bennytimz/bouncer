"""Contact sheet of review stills: python tools/sheet.py out.png a.png b.png ..."""
import sys
from PIL import Image, ImageDraw
files = sys.argv[2:]
cols = 2
w, h = 960, 540
sheet = Image.new('RGB', (cols * w, ((len(files) + cols - 1) // cols) * h), (255, 0, 255))
for i, f in enumerate(files):
    im = Image.open(f).resize((w, h), Image.LANCZOS)
    ImageDraw.Draw(im).text((8, 6), f.split('/')[-1], fill=(255, 255, 0))
    sheet.paste(im, ((i % cols) * w, (i // cols) * h))
sheet.save(sys.argv[1])
