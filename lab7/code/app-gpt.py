from __future__ import annotations

import argparse
import json
import os
import re
from dataclasses import dataclass
from typing import Dict, List, Set, Tuple

from PyPDF2 import PdfReader


# ---------- Regular expressions ----------
# Horizontal whitespace (avoid spanning across lines too aggressively)
HWS = r"[ \t\u00A0\u2000-\u200B]*"
NUM = r"(?P<num>\d+(?:\.\d+)*)"  # 1, 2, 1.1, 2.3.4

# Caption labels (case-insensitive, but caption is expected at the start of a line).
# We also try to reduce false positives by requiring that after the number we see:
#   - punctuation typical for captions (., :, dash variants, "("), OR
#   - whitespace then an uppercase letter (often how captions start)
CAPTION_PATTERN = rf"""
(?mx)                             # multiline + verbose
^ {HWS}
(?P<label>
    Рисунок | Рис\.? |
    Таблица | Табл\.? |
    Listing
)
{HWS}
{NUM}
(?= {HWS} (?: [\.\:\-\—\–\(] | {HWS}[A-ZА-ЯЁ] | $ ) )
"""

# In-text reference labels (case-insensitive). End boundary is done via lookahead (?=\D|$)
# so "рис. 1," or "табл. 2)." are both fine.
REF_PATTERN = rf"""
(?ix)                             # ignorecase + verbose
\b
(?: рисунке | рис\.? | таблице | табл\.? | листинге )
{HWS}
{NUM}
(?= \D | $ )
"""

CAPTION_RE = re.compile(CAPTION_PATTERN, flags=re.MULTILINE | re.IGNORECASE | re.UNICODE | re.VERBOSE)
REF_RE = re.compile(REF_PATTERN, flags=re.IGNORECASE | re.UNICODE | re.VERBOSE)


def _num_sort_key(n: str) -> Tuple[int, ...]:
    # "2.10" should sort after "2.2"
    return tuple(int(part) for part in n.split("."))


def resolve_pdf_path(title_or_path: str) -> str:
    """
    Only a "title" is passed in; interpret it as:
      1) an existing path, OR
      2) title + ".pdf", OR
      3) a best match in the current directory (contains title, case-insensitive)
    """
    if os.path.isfile(title_or_path):
        return title_or_path

    if not title_or_path.lower().endswith(".pdf"):
        candidate = title_or_path + ".pdf"
        if os.path.isfile(candidate):
            return candidate

    wanted = os.path.splitext(os.path.basename(title_or_path))[0].lower()
    pdfs = [f for f in os.listdir(".") if f.lower().endswith(".pdf")]

    # Prefer exact basename match, then "contains"
    for f in pdfs:
        if os.path.splitext(f)[0].lower() == wanted:
            return f
    for f in pdfs:
        if wanted and wanted in os.path.splitext(f)[0].lower():
            return f

    raise FileNotFoundError(f"Could not find a PDF for input title/path: {title_or_path!r}")


@dataclass(frozen=True)
class CheckResult:
    all_mentioned: bool
    not_mentioned: List[str]
    mentions: List[dict]


def check_illustration_mentions(pdf_path: str) -> CheckResult:
    reader = PdfReader(pdf_path)

    captions: Set[str] = set()
    refs_by_num: Dict[str, Set[int]] = {}

    for page_idx, page in enumerate(reader.pages, start=1):
        text = page.extract_text() or ""

        # 1) Find captions on this page
        for m in CAPTION_RE.finditer(text):
            captions.add(m.group("num"))

        # 2) Remove caption "label + number" tokens so they aren't counted as "mentions"
        #    (especially important because "Рис." / "Табл." can appear in captions too).
        scrubbed = CAPTION_RE.sub(" ", text)
        # 3) Find references on this page
        for m in REF_RE.finditer(scrubbed):
            num = m.group("num")
            refs_by_num.setdefault(num, set()).add(page_idx)

    captions_sorted = sorted(captions, key=_num_sort_key)

    not_mentioned = [n for n in captions_sorted if n not in refs_by_num]
    mentions = [
        {"illustration": n, "mentioned_at": sorted(refs_by_num[n])}
        for n in captions_sorted
        if n in refs_by_num
    ]

    return CheckResult(
        all_mentioned=(len(not_mentioned) == 0),
        not_mentioned=not_mentioned,
        mentions=mentions,
    )


def main() -> None:
    parser = argparse.ArgumentParser(description="Check that every illustrative element is referenced in PDF text.")
    parser.add_argument("title", help="PDF title or filename (e.g., 'Report' or 'Report.pdf' or a full path)")
    args = parser.parse_args()

    pdf_path = resolve_pdf_path(args.title)
    result = check_illustration_mentions(pdf_path)

    out = {
        "all_mentioned": result.all_mentioned,
        "not_mentioned": result.not_mentioned,
        "mentions": result.mentions,
    }
    print(json.dumps(out, ensure_ascii=False, indent=2))


if __name__ == "__main__":
    main()