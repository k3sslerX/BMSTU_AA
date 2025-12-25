import re
import json
import sys
import PyPDF2
from typing import List, Dict, Set, Tuple

def extract_text_from_pdf(pdf_path: str) -> Dict[int, str]:
    """
    Extract text from each page of a PDF document.
    Returns a dictionary with page numbers as keys and text as values.
    """
    text_by_page = {}
    
    try:
        with open(pdf_path, 'rb') as file:
            pdf_reader = PyPDF2.PdfReader(file)
            
            for page_num in range(len(pdf_reader.pages)):
                page = pdf_reader.pages[page_num]
                text = page.extract_text()
                text_by_page[page_num + 1] = text  # Page numbers start from 1
                
    except FileNotFoundError:
        print(f"Error: File '{pdf_path}' not found.")
        sys.exit(1)
    except Exception as e:
        print(f"Error reading PDF: {e}")
        sys.exit(1)
    
    return text_by_page

def find_illustrative_elements(text_by_page: Dict[int, str]) -> List[str]:
    """
    Find all illustrative elements (figures, tables, listings) in the text.
    Returns a list of unique element identifiers (numbers).
    """
    # Pattern for captions: "Рисунок 1", "Рис. 2.1", "Таблица 3", "Табл. 4.2", "Listing 5"
    caption_pattern = re.compile(
        r'(?:Рисунок|Таблица|Listing)\s+(\d+(?:\.\d+)*)',
        re.IGNORECASE
    )
    
    found_elements = set()
    
    for page_text in text_by_page.values():
        matches = caption_pattern.findall(page_text)
        for match in matches:
            found_elements.add(match)
    
    return sorted(list(found_elements), key=lambda x: tuple(map(int, x.split('.'))))

def find_references(text_by_page: Dict[int, str], elements: List[str]) -> Dict[str, Set[int]]:
    """
    Find references to illustrative elements in the text.
    Returns a dictionary mapping element numbers to sets of page numbers where referenced.
    """
    # Patterns for references:
    # "рисунке 1", "рис. 2.1", "таблице 3", "табл. 4.2", "листинге 5"
    # Using word boundaries to avoid partial matches
    reference_patterns = [
        re.compile(r'(?:рисунке)\s+(\d+(?:\.\d+)*)\b', re.IGNORECASE),
        re.compile(r'(?:таблице)\s+(\d+(?:\.\d+)*)\b', re.IGNORECASE),
        re.compile(r'листинге\s+(\d+(?:\.\d+)*)\b', re.IGNORECASE),
        re.compile(r'((\d+(?:\.\d+)?)\)', re.IGNORECASE)
    ]
    
    references = {element: set() for element in elements}
    
    for page_num, page_text in text_by_page.items():
        for pattern in reference_patterns:
            matches = pattern.findall(page_text)
            for match in matches:
                if match in references:
                    references[match].add(page_num)
    
    return references

def generate_json_result(elements: List[str], references: Dict[str, Set[int]]) -> Dict:
    """
    Generate the JSON result in the specified format.
    """
    not_mentioned = [elem for elem in elements if not references[elem]]
    all_mentioned = len(not_mentioned) == 0
    
    mentions = []
    for element in elements:
        if references[element]:
            mentions.append({
                "illustration": element,
                "mentioned_at": sorted(list(references[element]))
            })
        else:
            mentions.append({
                "illustration": element,
                "mentioned_at": []
            })
    
    return {
        "all_mentioned": all_mentioned,
        "not_mentioned": not_mentioned,
        "mentions": mentions
    }

def main():
    if len(sys.argv) != 2:
        print("Usage: python script.py <pdf_file_name>")
        sys.exit(1)
    
    pdf_file = sys.argv[1]
    
    if not pdf_file.endswith('.pdf'):
        pdf_file = pdf_file + '.pdf'
    
    # Step 1: Extract text from PDF
    print(f"Extracting text from {pdf_file}...")
    text_by_page = extract_text_from_pdf(pdf_file)
    
    # Step 2: Find illustrative elements
    print("Finding illustrative elements...")
    elements = find_illustrative_elements(text_by_page)
    print(f"Found {len(elements)} illustrative elements: {elements}")
    
    # Step 3: Find references to elements
    print("Finding references...")
    references = find_references(text_by_page, elements)
    
    # Step 4: Generate and output JSON result
    result = generate_json_result(elements, references)
    
    # Print JSON result
    print("\n" + json.dumps(result, indent=2, ensure_ascii=False))
    
    # Optionally save to file
    # output_file = pdf_file.replace('.pdf', '_result.json')
    # with open(output_file, 'w', encoding='utf-8') as f:
    #     json.dump(result, f, indent=2, ensure_ascii=False)
    # print(f"\nResults also saved to {output_file}")

if __name__ == "__main__":
    main()