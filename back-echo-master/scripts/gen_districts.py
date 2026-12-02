#!/usr/bin/env python3
"""Tumanlar katalogini yaratadi.

Kirish:  scripts/districts.raw.json  (standart lotin: oʻ, gʻ, sh, ch)
Chiqish: internal/entity/districts.json                      (backend, embed)
         ../mini-app-shablon/src/shared/config/districts.ts  (frontend)

O'zbekcha nomlar 2026-yilgi yangi alifboga o'giriladi: oʻ→ö, gʻ→ğ, sh→ş, ch→ç (tutuq belgisi ʼ qoladi).
Ishlatish:  python3 scripts/gen_districts.py [raw.json]
"""
import json
import pathlib
import re
import sys

HERE = pathlib.Path(__file__).resolve().parent.parent  # back-echo-master
RAW = pathlib.Path(sys.argv[1]) if len(sys.argv) > 1 else HERE / "scripts/districts.raw.json"
GO_OUT = HERE / "internal/entity/districts.json"
TS_OUT = HERE.parent / "mini-app-shablon/src/shared/config/districts.ts"

REGION_ORDER = [
    "toshkent_sh", "toshkent_v", "andijon", "buxoro", "fargona", "jizzax", "xorazm",
    "namangan", "navoiy", "qashqadaryo", "qoraqalpogiston", "samarqand", "sirdaryo", "surxondaryo",
]

# oʻ/gʻ belgisining hamma uchraydigan variantlari: ʻ ‘ ' ` ’
TURNED = "[ʻ‘'`’]"


def new_alphabet(text: str) -> str:
    text = re.sub("o" + TURNED, "ö", text)
    text = re.sub("O" + TURNED, "Ö", text)
    text = re.sub("g" + TURNED, "ğ", text)
    text = re.sub("G" + TURNED, "Ğ", text)
    text = text.replace("SH", "Ş").replace("Sh", "Ş").replace("sh", "ş")
    text = text.replace("CH", "Ç").replace("Ch", "Ç").replace("ch", "ç")
    # qolgan apostroflar — tutuq belgisi
    text = re.sub("[’']", "ʼ", text)
    return text


def main() -> None:
    raw = json.loads(RAW.read_text(encoding="utf-8"))
    regions = raw["regions"]
    missing = [r for r in REGION_ORDER if r not in regions]
    extra = [r for r in regions if r not in REGION_ORDER]
    if missing or extra:
        sys.exit(f"regions mismatch: missing={missing} extra={extra}")

    seen = set()
    out = {"regions": {}}
    for code in REGION_ORDER:
        r = regions[code]
        items = []
        for it in r["items"]:
            c = it["code"]
            if not re.fullmatch(r"[a-z][a-z0-9_]*", c):
                sys.exit(f"bad code {c!r} in {code}")
            if c in seen:
                sys.exit(f"duplicate code {c!r}")
            seen.add(c)
            items.append({"code": c, "type": it.get("type", "district"), "uz": new_alphabet(it["uz"]), "ru": it["ru"]})
        out["regions"][code] = {"uz": new_alphabet(r["uz"]), "ru": r["ru"], "items": items}

    GO_OUT.write_text(json.dumps(out, ensure_ascii=False, indent=1) + "\n", encoding="utf-8")

    lines = [
        "// AVTOMATIK YARATILGAN — tahrirlamang. Manba: districts.raw.json,",
        "// skript: back-echo-master/scripts/gen_districts.py (backend bilan bir xil kodlar).",
        "import type { RegionCode } from './catalog'",
        "",
        "export interface District {",
        "  code: string",
        "  /** viloyat markazi yoki viloyatga bo'ysunuvchi shahar */",
        "  city: boolean",
        "  uz: string",
        "  ru: string",
        "}",
        "",
        "export const DISTRICTS: Record<RegionCode, District[]> = {",
    ]
    for code in REGION_ORDER:
        lines.append(f"  {code}: [")
        for it in out["regions"][code]["items"]:
            lines.append(
                "    { code: %s, city: %s, uz: %s, ru: %s },"
                % (json.dumps(it["code"]), "true" if it["type"] == "city" else "false",
                   json.dumps(it["uz"], ensure_ascii=False), json.dumps(it["ru"], ensure_ascii=False))
            )
        lines.append("  ],")
    lines.append("}")
    lines.append("")
    TS_OUT.write_text("\n".join(lines), encoding="utf-8")

    total = sum(len(out["regions"][c]["items"]) for c in REGION_ORDER)
    print(f"{total} ta tuman/shahar -> {GO_OUT.relative_to(HERE.parent)}, {TS_OUT.relative_to(HERE.parent)}")


if __name__ == "__main__":
    main()
