import re
import json
import sys
from pathlib import Path
from PyPDF2 import PdfReader

def extract_text_from_pdf(pdf_path):
    """Extract text from all pages of a PDF file."""
    reader = PdfReader(pdf_path)
    text_pages = []
    for page in reader.pages:
        text = page.extract_text()
        if text is None:
            text = ""
        text_pages.append(text)
    return text_pages

def find_illustrations_and_refs(text_pages):
    """
    Scan all pages for captions and references.
    Returns:
        captions: set of found illustration numbers (as strings)
        ref_map: dict mapping illustration number -> list of page numbers (1-indexed) where referenced
    """
    # Patterns for CAPTIONS (at start of line or after whitespace)
    caption_patterns = [
        r'(?:^|\s)(Рисунок)\s*(\d+(?:\.\d+)*)',   # Figure
        r'(?:^|\s)(Таблица)\s*(\d+(?:\.\d+)*)',  # Table
        r'(?:^|\s)(Листинг)\s*(\d+(?:\.\d+)*)'        # Listing
        r'\(\d+(?:\.\d+)?\)'
    ]

    # Patterns for REFERENCES (in text)
    ref_patterns = [
        r'(?:^|\s)(рисунке)\s*(\d+(?:\.\d+)*)',   # Figure ref
        r'(?:^|\s)(таблице)\s*(\d+(?:\.\d+)*)',  # Table ref
        r'(?:^|\s)(листинге)\s*(\d+(?:\.\d+)*)'         # Listing ref
        r'\(\d+(?:\.\d+)?\)'
    ]

    captions = set()
    ref_map = {}

    # Normalize number: remove trailing dot if any (e.g., "1." -> "1" is not needed; we keep as-is)
    # But ensure we compare same representation
    def normalize_num(num_str):
        # Keep as string; remove any trailing non-digit (unlikely, but safe)
        return num_str.rstrip('.')

    # Step 1: Find all captions
    for page_num, text in enumerate(text_pages, start=1):
        for pattern in caption_patterns:
            matches = re.findall(pattern, text, flags=re.IGNORECASE | re.UNICODE)
            for match in matches:
                num = normalize_num(match[-1])
                captions.add(num)

    # Step 2: Find all references
    for page_num, text in enumerate(text_pages, start=1):
        for pattern in ref_patterns:
            matches = re.findall(pattern, text, flags=re.IGNORECASE | re.UNICODE)
            for match in matches:
                num = normalize_num(match[-1])
                if num not in ref_map:
                    ref_map[num] = []
                if page_num not in ref_map[num]:
                    ref_map[num].append(page_num)

    return captions, ref_map

def main(pdf_title):
    pdf_path = Path(pdf_title)
    if not pdf_path.is_file():
        print(json.dumps({"error": f"File not found: {pdf_title}"}))
        return

    try:
        text_pages = extract_text_from_pdf(pdf_path)
    except Exception as e:
        print(json.dumps({"error": f"Failed to read PDF: {str(e)}"}))
        return

    captions, ref_map = find_illustrations_and_refs(text_pages)

    # Convert to sorted list for consistent output
    caption_list = sorted(captions, key=lambda x: [int(part) for part in x.split('.')])

    not_mentioned = []
    mentions = []

    for cap in caption_list:
        if cap in ref_map:
            mentions.append({
                "illustration": cap,
                "mentioned_at": sorted(ref_map[cap])
            })
        else:
            not_mentioned.append(cap)

    all_mentioned = len(not_mentioned) == 0

    result = {
        "all_mentioned": all_mentioned,
        "not_mentioned": not_mentioned,
        "mentions": mentions
    }

    print(json.dumps(result, ensure_ascii=False, indent=2))

if __name__ == "__main__":
    if len(sys.argv) != 2:
        print("Usage: python script.py <pdf_filename>")
        sys.exit(1)
    main(sys.argv[1])